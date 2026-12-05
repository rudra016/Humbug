-- name: ListUnscoredPersonas :many
SELECT persona_id, score_gen FROM round_personas
WHERE round_id = $1 AND scored_at IS NULL
ORDER BY persona_id;

-- name: GetScoringInput :one
SELECT rp.score_gen, rp.scored_at, r.validator, r.status AS round_status,
    pr.name AS project_name, pr.workspace_id, pr.bot_profile,
    p.name AS persona_name, v.brief, v.expected, v.unknown_terms
FROM round_personas rp
JOIN rounds r ON r.id = rp.round_id
JOIN projects pr ON pr.id = r.project_id
JOIN personas p ON p.id = rp.persona_id
JOIN persona_versions v ON v.persona_id = rp.persona_id AND v.version = rp.persona_version
WHERE rp.round_id = $1 AND rp.persona_id = $2;

-- name: ListDoneRunsForPersona :many
SELECT id, repeat_index, transcript FROM runs
WHERE round_id = $1 AND persona_id = $2 AND status = 'done'
ORDER BY repeat_index;

-- name: DeletePersonaScores :exec
DELETE FROM scores WHERE round_id = $1 AND persona_id = $2;

-- name: DeletePersonaScoreErrors :exec
DELETE FROM score_errors WHERE round_id = $1 AND persona_id = $2;

-- name: InsertScore :exec
INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, value, reason, evidence, model, prompt_version, raw)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: InsertScoreError :exec
INSERT INTO score_errors (round_id, persona_id, run_id, validator, error)
VALUES ($1, $2, $3, $4, $5);

-- name: MarkPersonaScored :execrows
-- No row when a retry reset the persona after the job started (score_gen
-- moved on) or one of its runs is back in the queue: the job's scores are stale.
UPDATE round_personas AS rp SET scored_at = now()
WHERE rp.round_id = $1 AND rp.persona_id = $2 AND rp.score_gen = $3 AND rp.scored_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM runs x WHERE x.round_id = rp.round_id AND x.persona_id = rp.persona_id
                  AND x.status IN ('queued', 'running'));

-- name: ResetPersonaScoring :exec
UPDATE round_personas SET scored_at = NULL, score_gen = score_gen + 1
WHERE round_id = $1 AND persona_id = $2;

-- name: FinishScoringIfDone :execrows
UPDATE rounds AS rd SET status = 'done', finished_at = now()
WHERE rd.id = $1 AND rd.status = 'scoring'
  AND NOT EXISTS (SELECT 1 FROM round_personas x WHERE x.round_id = rd.id AND x.scored_at IS NULL);

-- name: ListRunScores :many
-- A run's own scores plus its persona's same_actions score, in report order.
SELECT * FROM scores
WHERE run_id = sqlc.arg(run_id)
   OR (round_id = sqlc.arg(round_id) AND persona_id = sqlc.arg(persona_id) AND run_id IS NULL)
ORDER BY array_position(ARRAY['understanding', 'only_asked', 'plain_language', 'same_actions'], validator);

-- name: ListRoundScoring :many
-- Each pinned persona's scoring state; a change means scores came or went.
SELECT persona_id, scored_at, score_gen FROM round_personas
WHERE round_id = $1
ORDER BY persona_id;

-- name: ListRoundScores :many
SELECT sqlc.embed(s), ru.repeat_index
FROM scores s
LEFT JOIN runs ru ON ru.id = s.run_id
WHERE s.round_id = $1
ORDER BY s.persona_id, ru.repeat_index NULLS LAST,
    array_position(ARRAY['understanding', 'only_asked', 'plain_language', 'same_actions'], s.validator);

-- name: ListRoundScoreErrors :many
SELECT persona_id, run_id, validator, error FROM score_errors
WHERE round_id = $1
ORDER BY created_at, id;

-- name: StartRescore :execrows
-- Only a done round with a validator can be scored again.
UPDATE rounds SET status = 'scoring', finished_at = NULL
WHERE id = $1 AND status = 'done' AND validator <> '{}'::jsonb;

-- name: ResetRoundScoring :exec
UPDATE round_personas SET scored_at = NULL, score_gen = score_gen + 1
WHERE round_id = $1;

-- name: DeleteRoundScores :exec
DELETE FROM scores WHERE round_id = $1;

-- name: DeleteRoundScoreErrors :exec
DELETE FROM score_errors WHERE round_id = $1;
