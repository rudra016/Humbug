-- name: CreateAnalysis :one
-- No row while another analysis of the project is queued or running.
INSERT INTO project_analyses (project_id, version, model, created_by)
SELECT sqlc.arg(project_id), coalesce(max(a.version), 0) + 1, sqlc.arg(model), sqlc.narg(created_by)
FROM project_analyses a
WHERE a.project_id = sqlc.arg(project_id)
HAVING NOT EXISTS (SELECT 1 FROM project_analyses x WHERE x.project_id = sqlc.arg(project_id) AND x.status IN ('queued', 'running'))
RETURNING *;

-- name: GetLatestAnalysis :one
SELECT * FROM project_analyses
WHERE project_id = $1
ORDER BY version DESC
LIMIT 1;

-- name: GetAnalysisForWork :one
SELECT sqlc.embed(a), p.name AS project_name, p.bot_config, p.bot_context, p.workspace_id
FROM project_analyses a
JOIN projects p ON p.id = a.project_id
WHERE a.id = $1;

-- name: StartAnalysis :execrows
UPDATE project_analyses SET status = 'running', started_at = now()
WHERE id = $1 AND status = 'queued';

-- name: SaveAnalysisProbes :exec
UPDATE project_analyses SET probes = $2
WHERE id = $1 AND status = 'running';

-- name: FinishAnalysis :exec
UPDATE project_analyses SET status = $2, probes = $3, profile = $4, error = $5,
    prompt_version = $6, input_tokens = $7, output_tokens = $8, finished_at = now()
WHERE id = $1 AND status = 'running';

-- name: SetProjectProfile :exec
UPDATE projects SET bot_profile = $2, updated_at = now()
WHERE id = $1;

-- name: FailStaleAnalyses :execrows
-- An analysis whose job ended without finishing it (discarded, or the worker
-- died) would stay queued or running and block the next one.
UPDATE project_analyses
SET status = 'failed', finished_at = now(),
    error = 'the analysis stopped without finishing; start it again'
WHERE project_id = sqlc.arg(project_id)
  AND ((status = 'queued' AND created_at < sqlc.arg(stale_before))
    OR (status = 'running' AND started_at < sqlc.arg(stale_before)));
