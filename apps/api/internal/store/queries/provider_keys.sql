-- name: UpsertProviderKey :one
INSERT INTO provider_keys (workspace_id, provider, ciphertext, wrapped_dek, last4, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (workspace_id, provider) DO UPDATE SET
    ciphertext  = EXCLUDED.ciphertext,
    wrapped_dek = EXCLUDED.wrapped_dek,
    last4       = EXCLUDED.last4,
    created_by  = EXCLUDED.created_by,
    created_at  = now()
RETURNING provider, last4, created_at;

-- name: ListProviderKeys :many
SELECT provider, last4, created_at FROM provider_keys
WHERE workspace_id = $1
ORDER BY provider;

-- name: GetProviderKey :one
SELECT * FROM provider_keys
WHERE workspace_id = $1 AND provider = $2;

-- name: DeleteProviderKey :execrows
DELETE FROM provider_keys
WHERE workspace_id = $1 AND provider = $2;
