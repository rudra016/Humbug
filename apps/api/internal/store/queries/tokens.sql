-- Project API tokens and the agent spending cap (plan.md section 7a).

-- name: CreateProjectToken :one
INSERT INTO project_tokens (project_id, name, prefix, token_hash, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, prefix, created_by, created_at, last_used_at;

-- name: ListProjectTokens :many
SELECT id, name, prefix, created_by, created_at, last_used_at
FROM project_tokens
WHERE project_id = $1 AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: RevokeProjectToken :execrows
UPDATE project_tokens SET revoked_at = now()
WHERE project_id = $1 AND id = $2 AND revoked_at IS NULL;

-- name: GetTokenPrincipal :one
-- A live token with its project and workspace.
SELECT t.id, t.project_id, t.created_by, p.slug, p.workspace_id
FROM project_tokens t
JOIN projects p ON p.id = t.project_id
WHERE t.token_hash = $1 AND t.revoked_at IS NULL;

-- name: TouchProjectToken :exec
UPDATE project_tokens SET last_used_at = now()
WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute');

-- name: SetAgentCap :exec
UPDATE projects SET agent_daily_cap_microusd = $2, updated_at = now() WHERE id = $1;

-- name: LockProjectForCap :one
-- Serializes agent rechecks of one project while the cap is checked.
SELECT agent_daily_cap_microusd FROM projects WHERE id = $1 FOR UPDATE;

-- name: AgentRoundsToday :many
-- Rounds an API token started today (UTC), with their estimate.
SELECT id, status, agent_estimate_microusd FROM rounds
WHERE project_id = $1 AND started_by_token IS NOT NULL
  AND created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC';

-- name: AgentUsageToday :many
-- Tokens those rounds used, per round and model.
SELECT u.round_id, u.provider, u.model, sum(u.input_tokens)::bigint AS input_tokens, sum(u.output_tokens)::bigint AS output_tokens
FROM llm_usage u
JOIN rounds r ON r.id = u.round_id
WHERE r.project_id = $1 AND r.started_by_token IS NOT NULL
  AND r.created_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
GROUP BY u.round_id, u.provider, u.model;

-- name: RoundUsage :many
-- Tokens a round used, per model.
SELECT u.provider, u.model, sum(u.input_tokens)::bigint AS input_tokens, sum(u.output_tokens)::bigint AS output_tokens
FROM llm_usage u
WHERE u.round_id = $1
GROUP BY u.provider, u.model;

-- name: CountRoundRuns :one
SELECT count(*)::int FROM runs WHERE round_id = $1 AND status = 'done';

-- name: SetRoundStartedByToken :exec
UPDATE rounds SET started_by_token = $2, agent_estimate_microusd = $3 WHERE id = $1;

-- name: GetRoundAgentEstimate :one
SELECT agent_estimate_microusd FROM rounds WHERE id = $1;
