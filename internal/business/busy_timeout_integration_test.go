package business_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"goodreads-clone.com/internal/business"
)

func newFileBusiness(t *testing.T, name string) *business.Business {
	t.Helper()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), name)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })
	return b
}

// Journal mode is per file but a connection can only switch it with the pragma, so check that
// pooled connections report WAL.
func TestBusinessNew_UsesWALOnEveryPooledConnection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newFileBusiness(t, "wal.db")
	for i := 0; i < 3; i++ {
		conn, err := b.Storage.DB().Conn(ctx)
		require.NoError(t, err)
		var mode string
		require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode))
		assert.Equal(t, "wal", mode)
		defer func() { _ = conn.Close() }()
	}
}

// With WAL, an open read transaction on one connection must not stop another connection from
// writing (in rollback-journal mode the commit blocks until the reader ends, so Home's parallel
// GETs and writes collide).
func TestBusinessNew_WriterIsNotBlockedByOpenReader(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newFileBusiness(t, "reader.db")
	sqlDB := b.Storage.DB()
	_, err := sqlDB.ExecContext(ctx, "CREATE TABLE t (id INTEGER PRIMARY KEY, v INTEGER)")
	require.NoError(t, err)

	reader, err := sqlDB.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()
	_, err = reader.ExecContext(ctx, "BEGIN")
	require.NoError(t, err)
	var n int
	require.NoError(t, reader.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&n))

	wctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err = sqlDB.ExecContext(wctx, "INSERT INTO t (v) VALUES (1)")
	require.NoError(t, err, "write blocked by an open reader")
	_, _ = reader.ExecContext(ctx, "ROLLBACK")
}

// A read-then-write transaction (as in the storage layer's BeginTx users) overlapping another
// connection's write must wait for the lock instead of failing at once with SQLITE_BUSY.
func TestBusinessNew_ReadThenWriteTransactionSurvivesConcurrentWriter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newFileBusiness(t, "rtw.db")
	sqlDB := b.Storage.DB()
	_, err := sqlDB.ExecContext(ctx, "CREATE TABLE t (id INTEGER PRIMARY KEY, v INTEGER)")
	require.NoError(t, err)

	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	var n int
	require.NoError(t, tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&n))

	done := make(chan error, 1)
	go func() {
		_, err := sqlDB.ExecContext(ctx, "INSERT INTO t (v) VALUES (1)")
		done <- err
	}()
	time.Sleep(200 * time.Millisecond)

	_, err = tx.ExecContext(ctx, "INSERT INTO t (v) VALUES (2)")
	require.NoError(t, err, "upgrading read transaction to write failed")
	require.NoError(t, tx.Commit())
	require.NoError(t, <-done)
}
