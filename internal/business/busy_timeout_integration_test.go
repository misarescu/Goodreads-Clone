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

func TestBusinessNew_UsesWALAndBusyTimeoutOnEveryConnection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), "wal.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	for i := 0; i < 3; i++ {
		conn, err := b.Storage.DB().Conn(ctx)
		require.NoError(t, err)
		defer func() { _ = conn.Close() }()
		var mode string
		require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode))
		assert.Equal(t, "wal", mode, "connection %d", i)
		var timeout int
		require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout))
		assert.Equal(t, 5000, timeout, "connection %d", i)
	}
}

// In WAL mode a reader is not blocked by an open write transaction (it fails or waits in rollback mode).
func TestBusinessNew_ReadSucceedsImmediatelyDuringOpenWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), "rw.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	writer, err := b.Storage.DB().Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = writer.Close() }()
	_, err = writer.ExecContext(ctx, "BEGIN IMMEDIATE")
	require.NoError(t, err)
	_, err = writer.ExecContext(ctx, "INSERT INTO users (email, username, password_hash) VALUES ('w@x.com', 'w', 'h')")
	require.NoError(t, err)
	defer func() { _, _ = writer.ExecContext(ctx, "ROLLBACK") }()

	reader, err := b.Storage.DB().Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()
	start := time.Now()
	var n int
	require.NoError(t, reader.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&n))
	assert.Less(t, time.Since(start), time.Second)
}
