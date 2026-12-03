package business_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"goodreads-clone.com/internal/business"
	"goodreads-clone.com/internal/db"
)

// Foreign keys are enforced per SQLite connection, so every pooled connection must have them on.
func TestBusinessNew_EnablesForeignKeysOnEveryPooledConnection(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), "fk.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	sqlDB := b.Storage.DB()
	// Hold several connections at once so each one is distinct.
	var conns []*sql.Conn
	for i := 0; i < 4; i++ {
		conn, err := sqlDB.Conn(ctx)
		require.NoError(t, err)
		conns = append(conns, conn)
		var fk int
		require.NoError(t, conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk))
		assert.Equal(t, 1, fk, "connection %d has foreign keys off", i)
	}
	for _, c := range conns {
		_ = c.Close()
	}
}

func TestBusinessDeleteBook_RemovesTagsWhileOtherConnectionsAreOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, err := business.New(business.Config{DatabasePath: filepath.Join(t.TempDir(), "del.db")})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	book, err := b.CreateBook(ctx, db.CreateBookParams{Title: "Dune", Author: "Frank Herbert"})
	require.NoError(t, err)
	_, err = b.SetBookTags(ctx, book.ID, []string{"x-test"})
	require.NoError(t, err)

	// Hold connections so the pool has to open fresh ones for the delete.
	for i := 0; i < 4; i++ {
		conn, err := b.Storage.DB().Conn(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close() })
	}
	require.NoError(t, b.DeleteBook(ctx, book.ID))

	tags, total, err := b.ListTags(ctx, "x-test", 20, 0)
	require.NoError(t, err)
	assert.Empty(t, tags)
	assert.Zero(t, total)
}
