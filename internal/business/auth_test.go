package business

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"

	"goodreads-clone.com/internal/db"
	"goodreads-clone.com/internal/mocks"
	"goodreads-clone.com/internal/storage"
)

func newAuthBusiness(t *testing.T) (*Business, *mocks.MockUserRepository, *mocks.MockSessionRepository) {
	t.Helper()
	users := mocks.NewMockUserRepository(t)
	sessions := mocks.NewMockSessionRepository(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &Business{
		Storage: &storage.Storage{Users: users, Sessions: sessions},
		Now:     func() time.Time { return now },
	}, users, sessions
}

func TestRegister(t *testing.T) {
	ctx := context.Background()
	b, users, sessions := newAuthBusiness(t)

	var gotHash string
	users.EXPECT().Create(ctx, "ann@users.local", "ann", mock.Anything).
		Run(func(_ context.Context, _, _, hash string) { gotHash = hash }).
		Return(&db.User{ID: 4, Username: "ann", Email: "ann@users.local"}, nil)
	var gotTokenHash string
	sessions.EXPECT().Create(ctx, mock.Anything, int64(4), 30*24*time.Hour).
		Run(func(_ context.Context, h string, _ int64, _ time.Duration) { gotTokenHash = h }).
		Return(&db.Session{}, nil)

	sess, err := b.Register(ctx, "ann", "password1")
	require.NoError(t, err)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(gotHash), []byte("password1")))
	assert.Len(t, sess.Token, 43) // 32 bytes, base64url without padding
	assert.Equal(t, HashToken(sess.Token), gotTokenHash)
	assert.NotEqual(t, sess.Token, gotTokenHash)
	assert.Equal(t, time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC), sess.ExpiresAt)
}

func TestRegisterRejects(t *testing.T) {
	ctx := context.Background()
	b, users, _ := newAuthBusiness(t)

	_, err := b.Register(ctx, "  ", "password1")
	require.ErrorIs(t, err, ErrInvalidInput)
	_, err = b.Register(ctx, "ann", "short")
	require.ErrorIs(t, err, ErrInvalidInput)

	users.EXPECT().Create(ctx, mock.Anything, "ann", mock.Anything).
		Return(nil, &sqlite.Error{})
	_, err = b.Register(ctx, "ann", "password1")
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrUsernameTaken)
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.MinCost)
	require.NoError(t, err)
	user := &db.User{ID: 2, Username: "bob", PasswordHash: string(hash)}

	t.Run("success", func(t *testing.T) {
		b, users, sessions := newAuthBusiness(t)
		users.EXPECT().GetByUsername(ctx, "bob").Return(user, nil)
		sessions.EXPECT().Create(ctx, mock.Anything, int64(2), SessionTTL).Return(&db.Session{}, nil)
		sess, err := b.Login(ctx, "bob", "password1")
		require.NoError(t, err)
		assert.Equal(t, user, sess.User)
	})
	t.Run("wrong password", func(t *testing.T) {
		b, users, _ := newAuthBusiness(t)
		users.EXPECT().GetByUsername(ctx, "bob").Return(user, nil)
		_, err := b.Login(ctx, "bob", "nope-nope")
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})
	t.Run("unknown user", func(t *testing.T) {
		b, users, _ := newAuthBusiness(t)
		users.EXPECT().GetByUsername(ctx, "bob").Return(nil, sql.ErrNoRows)
		_, err := b.Login(ctx, "bob", "password1")
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})
	t.Run("storage error", func(t *testing.T) {
		b, users, _ := newAuthBusiness(t)
		users.EXPECT().GetByUsername(ctx, "bob").Return(nil, errors.New("boom"))
		_, err := b.Login(ctx, "bob", "password1")
		require.Error(t, err)
		assert.NotErrorIs(t, err, ErrInvalidCredentials)
	})
}

func TestUserForTokenAndLogout(t *testing.T) {
	ctx := context.Background()
	b, _, sessions := newAuthBusiness(t)
	h := HashToken("tok")
	sessions.EXPECT().GetUser(ctx, h).Return(&db.User{ID: 1}, nil).Once()
	u, err := b.UserForToken(ctx, "tok")
	require.NoError(t, err)
	assert.Equal(t, int64(1), u.ID)

	sessions.EXPECT().GetUser(ctx, h).Return(nil, sql.ErrNoRows).Once()
	_, err = b.UserForToken(ctx, "tok")
	require.ErrorIs(t, err, ErrUnauthenticated)

	sessions.EXPECT().Delete(ctx, h).Return(true, nil)
	assert.NoError(t, b.Logout(ctx, "tok"))
}

func TestRegisterAgainstDatabase(t *testing.T) {
	ctx := context.Background()
	b, err := New(Config{DatabasePath: t.TempDir() + "/auth.db"})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.Close() })

	sess, err := b.Register(ctx, "ann", "password1")
	require.NoError(t, err)
	assert.Equal(t, "ann@users.local", sess.User.Email)

	_, err = b.Register(ctx, "ann", "password2")
	require.ErrorIs(t, err, ErrUsernameTaken)

	user, err := b.UserForToken(ctx, sess.Token)
	require.NoError(t, err)
	assert.Equal(t, sess.User.ID, user.ID)

	login, err := b.Login(ctx, "ann", "password1")
	require.NoError(t, err)
	require.NoError(t, b.Logout(ctx, login.Token))
	_, err = b.UserForToken(ctx, login.Token)
	assert.ErrorIs(t, err, ErrUnauthenticated)
}

func TestChangePassword(t *testing.T) {
	ctx := context.Background()
	hash, err := bcrypt.GenerateFromPassword([]byte("oldpassword"), bcrypt.MinCost)
	require.NoError(t, err)
	user := &db.User{ID: 6, PasswordHash: string(hash)}

	t.Run("success", func(t *testing.T) {
		b, users, sessions := newAuthBusiness(t)
		var gotHash string
		users.EXPECT().UpdatePassword(ctx, int64(6), mock.Anything).
			Run(func(_ context.Context, _ int64, h string) { gotHash = h }).Return(nil)
		sessions.EXPECT().DeleteUserExcept(ctx, int64(6), HashToken("tok")).Return(int64(1), nil)
		require.NoError(t, b.ChangePassword(ctx, user, "tok", "oldpassword", "newpassword"))
		assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(gotHash), []byte("newpassword")))
	})
	t.Run("wrong current password", func(t *testing.T) {
		b, _, _ := newAuthBusiness(t)
		require.ErrorIs(t, b.ChangePassword(ctx, user, "tok", "bad", "newpassword"), ErrWrongPassword)
	})
	t.Run("new password rules", func(t *testing.T) {
		b, _, _ := newAuthBusiness(t)
		require.ErrorIs(t, b.ChangePassword(ctx, user, "tok", "oldpassword", "short"), ErrInvalidInput)
		long := strings.Repeat("a", 73)
		require.ErrorIs(t, b.ChangePassword(ctx, user, "tok", "oldpassword", long), ErrInvalidInput)
	})
	t.Run("storage errors", func(t *testing.T) {
		b, users, sessions := newAuthBusiness(t)
		users.EXPECT().UpdatePassword(ctx, int64(6), mock.Anything).Return(errors.New("boom")).Once()
		require.Error(t, b.ChangePassword(ctx, user, "tok", "oldpassword", "newpassword"))
		users.EXPECT().UpdatePassword(ctx, int64(6), mock.Anything).Return(nil).Once()
		sessions.EXPECT().DeleteUserExcept(ctx, int64(6), mock.Anything).Return(int64(0), errors.New("boom"))
		require.Error(t, b.ChangePassword(ctx, user, "tok", "oldpassword", "newpassword"))
	})
}
