package storage

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionRepository_CreateAndGetUser(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")

	session, err := s.Sessions.Create(ctx, "hash1", user.ID, time.Hour)
	require.NoError(t, err)
	assert.Equal(t, "hash1", session.TokenHash)
	assert.Equal(t, user.ID, session.UserID)
	assert.True(t, session.ExpiresAt.After(session.CreatedAt))

	got, err := s.Sessions.GetUser(ctx, "hash1")
	require.NoError(t, err)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, "alice", got.Username)

	_, err = s.Sessions.GetUser(ctx, "unknown")
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSessionRepository_CreateDuplicateHash(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")

	_, err := s.Sessions.Create(ctx, "hash1", user.ID, time.Hour)
	require.NoError(t, err)
	_, err = s.Sessions.Create(ctx, "hash1", user.ID, time.Hour)
	require.Error(t, err)
}

func TestSessionRepository_ExpiredSession(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")

	_, err := s.Sessions.Create(ctx, "old", user.ID, -time.Minute)
	require.NoError(t, err)
	_, err = s.Sessions.Create(ctx, "fresh", user.ID, time.Hour)
	require.NoError(t, err)

	_, err = s.Sessions.GetUser(ctx, "old")
	require.ErrorIs(t, err, sql.ErrNoRows)

	n, err := s.Sessions.DeleteExpired(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n)
	n, err = s.Sessions.DeleteExpired(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 0, n)

	_, err = s.Sessions.GetUser(ctx, "fresh")
	require.NoError(t, err)
}

func TestSessionRepository_GetUserTouchesLastUsed(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")

	_, err := s.Sessions.Create(ctx, "h", user.ID, time.Hour)
	require.NoError(t, err)
	_, err = s.DB().ExecContext(ctx, `UPDATE sessions SET last_used_at = '2000-01-01 00:00:00' WHERE token_hash = 'h'`)
	require.NoError(t, err)

	_, err = s.Sessions.GetUser(ctx, "h")
	require.NoError(t, err)

	var last time.Time
	require.NoError(t, s.DB().QueryRowContext(ctx, `SELECT last_used_at FROM sessions WHERE token_hash = 'h'`).Scan(&last))
	assert.Greater(t, last.Year(), 2000)
}

func TestSessionRepository_Delete(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")
	_, err := s.Sessions.Create(ctx, "h", user.ID, time.Hour)
	require.NoError(t, err)

	ok, err := s.Sessions.Delete(ctx, "h")
	require.NoError(t, err)
	assert.True(t, ok)
	ok, err = s.Sessions.Delete(ctx, "h")
	require.NoError(t, err)
	assert.False(t, ok)
	_, err = s.Sessions.GetUser(ctx, "h")
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSessionRepository_DeleteUserExcept(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	alice := createTestUser(t, s, "a@example.com", "alice")
	bob := createTestUser(t, s, "b@example.com", "bob")
	for _, h := range []string{"a1", "a2", "a3"} {
		_, err := s.Sessions.Create(ctx, h, alice.ID, time.Hour)
		require.NoError(t, err)
	}
	_, err := s.Sessions.Create(ctx, "b1", bob.ID, time.Hour)
	require.NoError(t, err)

	n, err := s.Sessions.DeleteUserExcept(ctx, alice.ID, "a2")
	require.NoError(t, err)
	assert.EqualValues(t, 2, n)

	_, err = s.Sessions.GetUser(ctx, "a2")
	require.NoError(t, err)
	_, err = s.Sessions.GetUser(ctx, "a1")
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = s.Sessions.GetUser(ctx, "b1")
	require.NoError(t, err)
}

func TestSessionRepository_CascadeOnUserDelete(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")
	_, err := s.Sessions.Create(ctx, "h", user.ID, time.Hour)
	require.NoError(t, err)

	require.NoError(t, s.Users.Delete(ctx, user.ID))
	_, err = s.Sessions.GetUser(ctx, "h")
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSessionRepository_CreateUnknownUser(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	_, err := s.Sessions.Create(context.Background(), "h", 999, time.Hour)
	require.Error(t, err)
}

func TestUserRepository_UpdatePassword(t *testing.T) {
	t.Parallel()
	s := newTestStorage(t)
	ctx := context.Background()
	user := createTestUser(t, s, "a@example.com", "alice")

	require.NoError(t, s.Users.UpdatePassword(ctx, user.ID, "new_hash"))
	got, err := s.Users.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "new_hash", got.PasswordHash)

	require.ErrorIs(t, s.Users.UpdatePassword(ctx, 999, "x"), sql.ErrNoRows)
}
