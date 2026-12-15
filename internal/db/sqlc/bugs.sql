-- name: CreateBug :one
INSERT INTO bugs (
    id,
    title,
    description,
    posted_by,
    status,
    priority,
    assigned_t0,
    created_at,
    updated_at
)
VALUES (
    gen_random_uuid(),
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    NOW(),
    NOW()
)
RETURNING id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at;

-- name: GetBugByID :one
SELECT id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at
FROM bugs
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateBug :one
UPDATE bugs
SET
    title = $2,
    description = $3,
    status = $4,
    priority = $5,
    assigned_t0 = $6,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at;

-- name: DeleteBugByID :one
UPDATE bugs
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id;

-- name: GetAllBugs :many
SELECT id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at
FROM bugs
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: ListBugs :many
SELECT id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at
FROM bugs
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: ListBugsFiltered :many
SELECT id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at
FROM bugs
WHERE deleted_at IS NULL
  AND (
    strpos(lower(title), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(description), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(status), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(priority), lower(sqlc.arg('search_term'))) > 0
  )
ORDER BY created_at DESC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: CountBugs :one
SELECT COUNT(*)::bigint
FROM bugs
WHERE deleted_at IS NULL;

-- name: CountBugsFiltered :one
SELECT COUNT(*)::bigint
FROM bugs
WHERE deleted_at IS NULL
  AND (
    strpos(lower(title), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(description), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(status), lower(sqlc.arg('search_term'))) > 0
    OR strpos(lower(priority), lower(sqlc.arg('search_term'))) > 0
  );

-- name: GetUserSpecificBugs :many
SELECT id, title, description, posted_by, created_at, updated_at, assigned_t0, assigned_by, status, priority, deleted_at
FROM bugs
WHERE posted_by = $1 AND deleted_at IS NULL;