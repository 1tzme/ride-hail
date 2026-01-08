-- name: AuthenticateUser :one
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE email = $1 AND status != 'BANNED';

-- name: GetActiveUserByEmail :one
SELECT id, created_at, updated_at, email, role, status, password_hash, attrs
FROM users
WHERE email = $1 AND status = 'ACTIVE';

-- name: VerifyUserExists :one
SELECT EXISTS(
    SELECT 1
    FROM users
    WHERE email = $1
) as exists;