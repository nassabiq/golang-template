-- name: FindUserByID :one
SELECT id, name, email, role_id, is_active, created_at, updated_at 
FROM users 
WHERE id = $1 AND deleted_at IS NULL LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (id, name, email, password, role_id, created_at, updated_at) 
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
RETURNING id, name, email, role_id, created_at, updated_at;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE deleted_at IS NULL;

-- name: ListUsers :many
SELECT id, name, email, role_id, is_active, created_at, updated_at 
FROM users 
WHERE deleted_at IS NULL 
ORDER BY created_at DESC 
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users 
SET 
  name = COALESCE(sqlc.narg('name'), name),
  email = COALESCE(sqlc.narg('email'), email),
  role_id = COALESCE(sqlc.narg('role_id'), role_id),
  updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING id, name, email, role_id, created_at, updated_at;
-- Note: The above UpdateUser query with COALESCE is a common pattern but standard SQLC might prefer explicit updates. 
-- For strict compliance with the dynamic update logic in the original code, we might need a dynamic query or just update all fields. 
-- However, standard SQL update usually updates specific fields. The original code was dynamic using string building.
-- SQLC doesn't support dynamic queries well. 
-- Alternative: Have specific update queries or fetch-update pattern. 
-- Given the "Update" method in UserRepo handles optional fields, SQLC might be tricky unless we use `sqlc.narg` (nullable arg) and `COALESCE`.
-- Let's try `COALESCE($2, name)` style.

-- name: SoftDeleteUser :exec
UPDATE users SET deleted_at = NOW(), updated_at = NOW() 
WHERE id = $1 AND deleted_at IS NULL;

-- name: FindUserByIDWithPassword :one
SELECT id, password FROM users WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdatePassword :exec
UPDATE users SET password = $1, updated_at = NOW() 
WHERE id = $2 AND deleted_at IS NULL;
