-- name: GetWorkspacePlan :one
SELECT plan FROM workspaces WHERE id = $1;

-- name: PlatformTokensThisMonth :one
-- Tokens this workspace used on platform keys since the start of the month (UTC).
SELECT coalesce(sum(input_tokens + output_tokens), 0)::bigint
FROM llm_usage
WHERE workspace_id = $1 AND key_source = 'platform'
  AND created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC';

-- name: InsertLLMUsage :exec
INSERT INTO llm_usage (workspace_id, provider, model, role, key_source, input_tokens, output_tokens, round_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: UsageThisMonth :many
SELECT provider, key_source,
    count(*)::bigint AS calls,
    coalesce(sum(input_tokens), 0)::bigint AS input_tokens,
    coalesce(sum(output_tokens), 0)::bigint AS output_tokens
FROM llm_usage
WHERE workspace_id = $1
  AND created_at >= date_trunc('month', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
GROUP BY provider, key_source
ORDER BY provider, key_source;
