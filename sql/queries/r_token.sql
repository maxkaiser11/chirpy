-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (token, created_at, updated_at, expires_at, revoked_at, user_id)
VALUES (
  $1,
  NOW(),
  NOW(),
  $2,
  $3,
  $4
  )
  RETURNING *;

-- name: DeleteAllRefreshTokens :exec
DELETE FROM refresh_tokens;

-- name: FindRefreshToken :one
SELECT * FROM refresh_tokens
  WHERE token = $1 AND revoked_at IS NULL AND expires_at > NOW();

-- name: UpdateRevokedAt :one
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE token = $1
RETURNING *;
