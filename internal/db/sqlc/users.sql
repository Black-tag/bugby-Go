-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, username, role_id, password_hash)
VALUES (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUserByEmail :one
SELECT id, username, email, password_hash, role_id, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL;

-- name: GetUserWithRoleByID :one
SELECT
    u.id,
    u.username,
    u.email,
    u.created_at,
    u.updated_at,
    r.name AS role_name
FROM users u
JOIN roles r ON u.role_id = r.id
WHERE u.id = $1 AND u.deleted_at IS NULL;

-- name: GetRoleByName :one
SELECT id, name, description, created_at
FROM roles
WHERE name = $1;

-- name: GetUserByID :one
SELECT id, username, email, password_hash, role_id, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateUser :one
UPDATE users
SET
    username = $2,
    email = $3,
    password_hash = $4,
    role_id = $5,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, username, email, password_hash, role_id, created_at, updated_at, deleted_at;

-- name: UpdateUserCredentials :exec
UPDATE users
SET
    email = $1,
    password_hash = $2,
    updated_at = Now()
WHERE id = $3;

-- name: GetRoleByID :one
SELECT role_id FROM users WHERE id = $1;

-- name: GetAllUsers :many
SELECT * FROM users
ORDER BY created_at DESC;

-- name: ListUsers :many
SELECT
    u.id,
    u.username,
    u.email,
    u.created_at,
    u.updated_at,
    r.name AS role_name
FROM users u
JOIN roles r ON u.role_id = r.id
WHERE u.deleted_at IS NULL
  AND (
    $3 = ''
    OR u.username ILIKE '%' || $3 || '%'
    OR u.email ILIKE '%' || $3 || '%'
    OR r.name ILIKE '%' || $3 || '%'
  )
ORDER BY u.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*)::bigint
FROM users u
JOIN roles r ON u.role_id = r.id
WHERE u.deleted_at IS NULL
  AND (
    $1 = ''
    OR u.username ILIKE '%' || $1 || '%'
    OR u.email ILIKE '%' || $1 || '%'
    OR r.name ILIKE '%' || $1 || '%'
  );

-- name: DeleteUserByID :one
UPDATE users
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id;