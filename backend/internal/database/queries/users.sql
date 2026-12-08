-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetOwnerByUsername :one
SELECT * FROM users WHERE role = 'owner' AND lower(username) = lower(sqlc.arg(username)::text);

-- name: ListUsers :many
SELECT * FROM users ORDER BY role, is_active DESC, name;

-- name: ListPinUsers :many
-- Shown on the shared-device login screen: names only.
SELECT id, name FROM users WHERE role = 'seller' AND is_active ORDER BY name;

-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :one
INSERT INTO users (role, name, username, password_hash, pin_hash, locale)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET name = $2, is_active = $3, updated_at = now() WHERE id = $1 RETURNING *;

-- name: SetUserPin :exec
UPDATE users SET pin_hash = $2, failed_logins = 0, locked_until = NULL, updated_at = now() WHERE id = $1;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: SetUserLocale :exec
UPDATE users SET locale = $2, updated_at = now() WHERE id = $1;

-- name: RecordLoginFailure :one
-- Five wrong attempts lock the account for five minutes.
UPDATE users
SET failed_logins = CASE WHEN failed_logins + 1 >= 5 THEN 0 ELSE failed_logins + 1 END,
    locked_until  = CASE WHEN failed_logins + 1 >= 5 THEN now() + interval '5 minutes' ELSE locked_until END
WHERE id = $1
RETURNING locked_until;

-- name: ResetLoginFailures :exec
UPDATE users SET failed_logins = 0, locked_until = NULL WHERE id = $1;

-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3);

-- name: UseRefreshToken :one
-- Rotates the token: it is revoked as it is used.
UPDATE refresh_tokens SET revoked_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
RETURNING user_id;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeUserRefreshTokens :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredRefreshTokens :exec
DELETE FROM refresh_tokens WHERE expires_at < now() - interval '1 day';

-- name: ListSettings :many
SELECT * FROM settings;

-- name: UpsertSetting :exec
INSERT INTO settings (key, value) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value;
