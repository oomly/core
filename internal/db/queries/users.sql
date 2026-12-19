-- name: CreateUser :one
INSERT INTO users (username, display_name)
VALUES ($1, $2)
RETURNING id, username, display_name, created_at, updated_at;

-- name: GetUser :one
SELECT id, username, display_name, created_at, updated_at FROM users WHERE id = $1;

-- name: UpdateUser :one
UPDATE users
SET username = $2, display_name = $3, updated_at = clock_timestamp()
WHERE id = $1
RETURNING id, username, display_name, created_at, updated_at;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;
