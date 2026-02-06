-- name: CreateUser :exec
INSERT INTO users (id, name, email, password, role_id, created_at, updated_at) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: FindUserByEmail :one
SELECT id, name, email, password, role_id, is_active, created_at, updated_at
FROM users
WHERE email = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: FindUserByID :one
SELECT id, name, email, password, role_id, is_active, created_at, updated_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;


-- name: UpdateUserPassword :exec
UPDATE users SET password = $1 WHERE id = $2;

-- name: StoreRefreshToken :exec
INSERT INTO refresh_tokens (id, user_id, token_hash, revoked, expires_at, created_at, updated_at) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: FindValidRefreshToken :one
SELECT id, user_id, token_hash, revoked, expires_at, created_at, updated_at FROM refresh_tokens 
WHERE token_hash = $1 AND revoked = false AND expires_at > NOW() LIMIT 1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked = true
WHERE token_hash = $1;

-- name: RevokeAllRefreshTokens :exec
UPDATE refresh_tokens SET revoked = true 
WHERE user_id = $1;

-- name: StorePasswordReset :exec
INSERT INTO password_resets (id, user_id, token_hash, expires_at, used, created_at, updated_at) 
VALUES ($1, $2, $3, $4, false, $5, $6);

-- name: FindValidPasswordReset :one
SELECT id, user_id, token_hash, expires_at, used, created_at, updated_at 
FROM password_resets WHERE token_hash = $1 AND used = false AND expires_at > NOW() LIMIT 1;

-- name: MarkPasswordResetUsed :exec
UPDATE password_resets
SET used = true WHERE id = $1;

-- name: FindRoleByName :one
SELECT id, name FROM roles WHERE name = $1 LIMIT 1;

-- name: FindRoleByID :one
SELECT id, name FROM roles WHERE id = $1 LIMIT 1;



-- name: ActivateUser :exec
UPDATE users SET is_active = true, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;

-- name: StoreEmailVerification :exec
INSERT INTO email_verifications (id, user_id, token_hash, expires_at, used, created_at, updated_at) 
VALUES ($1, $2, $3, $4, false, $5, $6);

-- name: FindValidEmailVerification :one
SELECT id, user_id, token_hash, expires_at, used, created_at, updated_at 
FROM email_verifications WHERE token_hash = $1 AND used = false AND expires_at > NOW() LIMIT 1;

-- name: MarkEmailVerificationUsed :exec
UPDATE email_verifications SET used = true, updated_at = NOW() WHERE id = $1;






