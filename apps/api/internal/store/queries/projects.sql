-- name: CreateProject :one
-- Returns no row when the slug is already taken in this workspace, so the
-- caller can retry with a suffixed slug.
INSERT INTO projects (workspace_id, name, slug, bot_config, bot_context, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id, slug) DO NOTHING
RETURNING *;

-- name: ListProjects :many
SELECT * FROM projects
WHERE workspace_id = $1
ORDER BY created_at DESC, id;

-- name: GetProjectBySlug :one
SELECT * FROM projects
WHERE workspace_id = $1 AND slug = $2;
