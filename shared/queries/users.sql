-- name: CreateUser :one
INSERT INTO users (email, role, status, password_hash, attrs)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, created_at, updated_at, email, role, status, password_hash, attrs;

-- name: GetUserByID :one
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE email = $1;

-- name: ListUsersByRole :many
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE role = $1
ORDER BY created_at DESC;

-- name: ListUsersByStatus :many
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE status = $1
ORDER BY created_at DESC;

-- name: UpdateUserStatus :one
UPDATE users
SET status = $1, updated_at = now()
WHERE id = $2
RETURNING id, created_at, updated_at, email, role, status, password_hash, attrs;

-- name: UpdateUserAttrs :one
UPDATE users
SET attrs = $1, updated_at = now()
WHERE id = $2
RETURNING id, created_at, updated_at, email, role, status, password_hash, attrs;

-- name: UpdateUserPassword :one
UPDATE users
SET password_hash = $1, updated_at = now()
WHERE id = $2
RETURNING id, created_at, updated_at, email, role, status, password_hash, attrs;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;
