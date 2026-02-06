-- name: FindAll :many
SELECT * FROM {{MODULE|lower}}s
LIMIT $1 OFFSET $2;

-- name: FindById :one
SELECT * FROM {{MODULE|lower}}s
WHERE id = $1 LIMIT 1;

-- name: Count :one
SELECT COUNT(*) FROM {{MODULE|lower}}s;

-- name: Create :one
INSERT INTO {{MODULE|lower}}s (
    id, created_at, updated_at
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: Update :one
UPDATE {{MODULE|lower}}s
SET 
    updated_at = $2
WHERE id = $1
RETURNING *;

-- name: Delete :exec
DELETE FROM {{MODULE|lower}}s
WHERE id = $1;
