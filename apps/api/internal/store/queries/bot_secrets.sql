-- name: ListBotSecretNames :many
SELECT name, updated_by, updated_at FROM project_bot_secrets
WHERE project_id = $1
ORDER BY name;

-- name: ListBotSecrets :many
-- For building a bot: every secret, still encrypted.
SELECT name, ciphertext, wrapped_dek FROM project_bot_secrets
WHERE project_id = $1;

-- name: CountBotSecrets :one
SELECT count(*)::int FROM project_bot_secrets WHERE project_id = $1;

-- name: UpsertBotSecret :one
INSERT INTO project_bot_secrets (project_id, name, ciphertext, wrapped_dek, updated_by)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (project_id, name) DO UPDATE SET
    ciphertext  = EXCLUDED.ciphertext,
    wrapped_dek = EXCLUDED.wrapped_dek,
    updated_by  = EXCLUDED.updated_by,
    updated_at  = now()
RETURNING name, updated_by, updated_at;

-- name: DeleteBotSecret :execrows
DELETE FROM project_bot_secrets WHERE project_id = $1 AND name = $2;
