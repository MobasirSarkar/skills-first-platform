-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (user_id, token_hash, session_id, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens WHERE token_hash = $1;

-- name: MarkRefreshTokenUsed :exec
UPDATE refresh_tokens SET used_at = now() WHERE id = $1;

-- name: RevokeUserTokens :exec
UPDATE refresh_tokens SET used_at = now() WHERE user_id = $1 AND used_at IS NULL;
