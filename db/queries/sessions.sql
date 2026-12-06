-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES (
    sqlc.arg('token_hash'),
    sqlc.arg('user_id'),
    datetime('now', printf('%+d seconds', CAST(sqlc.arg('ttl_seconds') AS INTEGER)))
)
RETURNING *;

-- name: GetSessionUser :one
SELECT u.id, u.email, u.username, u.password_hash, u.created_at, u.updated_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = ? AND s.expires_at > datetime('now');

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = CURRENT_TIMESTAMP WHERE token_hash = ?;

-- name: DeleteSession :execrows
DELETE FROM sessions WHERE token_hash = ?;

-- name: DeleteUserSessionsExcept :execrows
DELETE FROM sessions WHERE user_id = ? AND token_hash != ?;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= datetime('now');
