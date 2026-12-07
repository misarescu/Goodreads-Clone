package business_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"goodreads-clone.com/internal/business"
)

// A read or write that overlaps another connection's write lock must wait instead of failing
// at once with SQLITE_BUSY (which the server turns into a 500).
func TestBusinessNew_ConcurrentWriterDoesNotMakeOtherConnectionsFailWithBusy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), "busy.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	sqlDB := b.Storage.DB()
	writer, err := sqlDB.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = writer.Close() }()
	_, err = writer.ExecContext(ctx, "BEGIN IMMEDIATE")
	require.NoError(t, err)

	go func() {
		time.Sleep(300 * time.Millisecond)
		_, _ = writer.ExecContext(context.Background(), "COMMIT")
	}()

	other, err := sqlDB.Conn(ctx)
	require.NoError(t, err)
	defer func() { _ = other.Close() }()
	// A second writer must wait for the lock rather than fail immediately.
	_, err = other.ExecContext(ctx, "BEGIN IMMEDIATE")
	require.NoError(t, err, "second writer failed instead of waiting on the lock")
	_, _ = other.ExecContext(ctx, "COMMIT")
}
