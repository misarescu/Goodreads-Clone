package storage

import (
	"context"
	"fmt"
	"time"

	"goodreads-clone.com/internal/db"
)

type sessionRepository struct {
	queries *db.Queries
}

func (r *sessionRepository) Create(
	ctx context.Context, tokenHash string, userID int64, ttl time.Duration,
) (*db.Session, error) {
	session, err := r.queries.CreateSession(ctx, db.CreateSessionParams{
		TokenHash:  tokenHash,
		UserID:     userID,
		TtlSeconds: int64(ttl.Seconds()),
	})
	if err != nil {
		return nil, fmt.Errorf("create session query failed: %w", err)
	}
	return &session, nil
}

func (r *sessionRepository) GetUser(ctx context.Context, tokenHash string) (*db.User, error) {
	user, err := r.queries.GetSessionUser(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("get session user query failed: %w", err)
	}
	if err := r.queries.TouchSession(ctx, tokenHash); err != nil {
		return nil, fmt.Errorf("touch session query failed: %w", err)
	}
	return &user, nil
}

func (r *sessionRepository) Delete(ctx context.Context, tokenHash string) (bool, error) {
	n, err := r.queries.DeleteSession(ctx, tokenHash)
	if err != nil {
		return false, fmt.Errorf("delete session query failed: %w", err)
	}
	return n > 0, nil
}

func (r *sessionRepository) DeleteUserExcept(ctx context.Context, userID int64, keepTokenHash string) (int64, error) {
	n, err := r.queries.DeleteUserSessionsExcept(ctx, db.DeleteUserSessionsExceptParams{
		UserID:    userID,
		TokenHash: keepTokenHash,
	})
	if err != nil {
		return 0, fmt.Errorf("delete user sessions query failed: %w", err)
	}
	return n, nil
}

func (r *sessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	n, err := r.queries.DeleteExpiredSessions(ctx)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions query failed: %w", err)
	}
	return n, nil
}
