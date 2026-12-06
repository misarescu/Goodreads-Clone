package business

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"modernc.org/sqlite"
	sqlitelib "modernc.org/sqlite/lib"

	"goodreads-clone.com/internal/db"
)

const (
	// MinPasswordLength is the shortest password Register accepts.
	MinPasswordLength = 8
	// maxPasswordBytes is bcrypt's input limit; longer passwords would be silently truncated.
	maxPasswordBytes = 72
	// SessionTTL is how long a session token stays valid.
	SessionTTL = 30 * 24 * time.Hour
	tokenBytes = 32
	// placeholderEmailDomain completes the placeholder email of users who register without one.
	placeholderEmailDomain = "users.local"
)

var (
	// ErrInvalidInput is wrapped by errors for a rejected username or password.
	ErrInvalidInput = errors.New("invalid input")
	// ErrUsernameTaken means the username (or its placeholder email) is already in use.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrInvalidCredentials means the login failed; it does not say why.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUnauthenticated means the token is missing, unknown or expired.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrWrongPassword means the current password given to ChangePassword does not match.
	ErrWrongPassword = errors.New("current password is incorrect")
)

// dummyHash is compared against when a user does not exist, so login takes the same time either way.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

// Session is a freshly issued token with its owner. Only the token's hash is stored.
type Session struct {
	Token     string
	ExpiresAt time.Time
	User      *db.User
}

// HashPassword returns the bcrypt hash of a password after validating its length.
func HashPassword(password string) (string, error) {
	if len(password) < MinPasswordLength {
		return "", fmt.Errorf("%w: password must be at least %d characters", ErrInvalidInput, MinPasswordLength)
	}
	if len(password) > maxPasswordBytes {
		return "", fmt.Errorf("%w: password must be at most %d bytes", ErrInvalidInput, maxPasswordBytes)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hashing password: %w", err)
	}
	return string(hash), nil
}

// HashToken returns the hex SHA-256 of a token: the value stored in the sessions table.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func isUnique(err error) bool {
	var sqlErr *sqlite.Error
	return errors.As(err, &sqlErr) &&
		(sqlErr.Code() == sqlitelib.SQLITE_CONSTRAINT_UNIQUE || sqlErr.Code() == sqlitelib.SQLITE_CONSTRAINT_PRIMARYKEY)
}

// Register creates a user with a bcrypt-hashed password and the placeholder email
// <username>@users.local, then signs them in.
func (b *Business) Register(ctx context.Context, username, password string) (*Session, error) {
	if strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("%w: username is required", ErrInvalidInput)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	user, err := b.Storage.Users.Create(ctx, username+"@"+placeholderEmailDomain, username, hash)
	if err != nil {
		if isUnique(err) {
			return nil, ErrUsernameTaken
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return b.startSession(ctx, user)
}

// Login checks the credentials and issues a session. Every failure returns ErrInvalidCredentials
// (or a storage error), never a hint whether the user exists.
func (b *Business) Login(ctx context.Context, username, password string) (*Session, error) {
	user, err := b.Storage.Users.GetByUsername(ctx, username)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	return b.startSession(ctx, user)
}

func (b *Business) startSession(ctx context.Context, user *db.User) (*Session, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if _, err := b.Storage.Sessions.Create(ctx, HashToken(token), user.ID, SessionTTL); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	return &Session{Token: token, ExpiresAt: b.now().Add(SessionTTL).UTC(), User: user}, nil
}

// Logout deletes the session of token. Unknown tokens are not an error.
func (b *Business) Logout(ctx context.Context, token string) error {
	if _, err := b.Storage.Sessions.Delete(ctx, HashToken(token)); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// UserForToken returns the owner of an unexpired session token, or ErrUnauthenticated.
func (b *Business) UserForToken(ctx context.Context, token string) (*db.User, error) {
	user, err := b.Storage.Sessions.GetUser(ctx, HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthenticated
		}
		return nil, fmt.Errorf("failed to resolve session: %w", err)
	}
	return user, nil
}

// ChangePassword replaces the user's password after verifying the current one, applying the
// same rules as Register to the new one. It deletes the user's other sessions and keeps the
// session of keepToken valid. A wrong current password returns ErrWrongPassword.
func (b *Business) ChangePassword(ctx context.Context, user *db.User, keepToken, current, next string) error {
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(current)) != nil {
		return ErrWrongPassword
	}
	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := b.Storage.Users.UpdatePassword(ctx, user.ID, hash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	if _, err := b.Storage.Sessions.DeleteUserExcept(ctx, user.ID, HashToken(keepToken)); err != nil {
		return fmt.Errorf("failed to delete other sessions: %w", err)
	}
	return nil
}
