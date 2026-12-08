-- name: GetRoundShare :one
SELECT * FROM round_shares WHERE round_id = $1;

-- name: CreateRoundShare :one
-- Sharing a shared round keeps its link.
INSERT INTO round_shares (round_id, token, created_by)
VALUES ($1, $2, sqlc.narg(created_by))
ON CONFLICT (round_id) DO UPDATE SET token = round_shares.token
RETURNING *;

-- name: DeleteRoundShare :exec
DELETE FROM round_shares WHERE round_id = $1;

-- name: GetSharedRound :one
-- The round and project behind a share token.
SELECT s.round_id, s.created_at AS shared_at, p.id AS project_id, p.name AS project_name
FROM round_shares s
JOIN rounds r ON r.id = s.round_id
JOIN projects p ON p.id = r.project_id
WHERE s.token = $1;
