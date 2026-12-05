-- name: UpsertUser :exec
INSERT INTO users (id, email, name, image_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE
SET email = EXCLUDED.email,
    name = EXCLUDED.name,
    image_url = EXCLUDED.image_url,
    updated_at = now();

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: UpsertWorkspace :exec
INSERT INTO workspaces (id, name, slug, image_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    slug = EXCLUDED.slug,
    image_url = EXCLUDED.image_url,
    updated_at = now();

-- name: DeleteWorkspace :exec
DELETE FROM workspaces WHERE id = $1;

-- name: GetWorkspace :one
SELECT * FROM workspaces WHERE id = $1;

-- name: UpsertMember :exec
INSERT INTO workspace_members (workspace_id, user_id, role)
VALUES ($1, $2, $3)
ON CONFLICT (workspace_id, user_id) DO UPDATE
SET role = EXCLUDED.role,
    updated_at = now();

-- name: DeleteMember :exec
DELETE FROM workspace_members WHERE workspace_id = $1 AND user_id = $2;

-- name: GetMember :one
SELECT * FROM workspace_members WHERE workspace_id = $1 AND user_id = $2;

-- name: IdentitySynced :one
-- True when the user, and the workspace membership if one is given, already exist.
SELECT
    EXISTS (SELECT 1 FROM users u WHERE u.id = sqlc.arg(user_id)::text) AS user_ok,
    (sqlc.arg(workspace_id)::text = ''
     OR EXISTS (SELECT 1 FROM workspace_members m
                WHERE m.workspace_id = sqlc.arg(workspace_id)::text
                  AND m.user_id = sqlc.arg(user_id)::text
                  AND m.role = sqlc.arg(role)::text)) AS member_ok;

-- name: EnsureUser :exec
-- Creates a placeholder user (from a membership event) without overwriting a full record.
INSERT INTO users (id, email, name, image_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO NOTHING;
