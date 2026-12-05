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

-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: UpdateProject :one
-- Unset fields keep their value; set_context distinguishes "leave bot_context"
-- from "set it" (an empty string clears it).
UPDATE projects SET
    name        = coalesce(sqlc.narg(name), name),
    bot_config  = coalesce(sqlc.narg(bot_config), bot_config),
    bot_context = CASE WHEN sqlc.arg(set_context)::bool THEN nullif(sqlc.narg(bot_context)::text, '') ELSE bot_context END,
    updated_at  = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteProject :execrows
-- No row while a round is in progress: cancel it first.
DELETE FROM projects AS p
WHERE p.id = $1
  AND NOT EXISTS (SELECT 1 FROM rounds r WHERE r.project_id = p.id AND r.status IN ('pending', 'running', 'scoring'));
