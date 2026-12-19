-- name: RegisterAccount :one
INSERT INTO users (username, display_name, email, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING id, username, display_name, created_at, updated_at;

-- name: GetPasswordAccount :one
SELECT id, username, display_name, created_at, updated_at, password_hash
FROM users
WHERE email = $1 AND password_hash IS NOT NULL;

-- name: LockUser :one
SELECT id FROM users WHERE id = $1 FOR UPDATE;

-- name: CreateSession :execrows
INSERT INTO sessions (token_hash, user_id, expires_at)
SELECT sqlc.arg(token_hash), id, sqlc.arg(expires_at)
FROM users
WHERE id = sqlc.arg(user_id) AND password_hash = sqlc.arg(password_hash);

-- name: GetSessionUser :one
SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- name: UpdatePasswordCredential :execrows
UPDATE users SET password_hash = sqlc.arg(new_hash)
WHERE id = sqlc.arg(user_id) AND password_hash = sqlc.arg(old_hash);

-- name: GetUserPasswordHash :one
SELECT password_hash FROM users WHERE id = $1 AND password_hash IS NOT NULL;
