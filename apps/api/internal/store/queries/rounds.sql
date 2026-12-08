-- name: CountRounds :one
SELECT count(*) FROM rounds WHERE project_id = $1;

-- name: CreateRound :one
INSERT INTO rounds (project_id, label, repeats, max_turns, caller, validator, created_by, recheck_of)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: PinRoundPersonas :many
-- Pins every enabled persona's current version to the round.
INSERT INTO round_personas (round_id, persona_id, persona_version)
SELECT sqlc.arg(round_id), id, current_version
FROM personas
WHERE project_id = sqlc.arg(project_id) AND enabled
RETURNING persona_id;

-- name: PinChosenPersonas :many
-- Pins the current version of the chosen enabled personas.
INSERT INTO round_personas (round_id, persona_id, persona_version)
SELECT sqlc.arg(round_id), id, current_version
FROM personas
WHERE project_id = sqlc.arg(project_id) AND enabled AND id = ANY(sqlc.arg(persona_ids)::uuid[])
RETURNING persona_id;

-- name: PinRecheckPersonas :many
-- Pins the chosen personas of the source round with the versions it ran;
-- the baseline persona is marked.
INSERT INTO round_personas (round_id, persona_id, persona_version, baseline)
SELECT sqlc.arg(round_id), rp.persona_id, rp.persona_version, rp.persona_id = sqlc.narg(baseline)::uuid
FROM round_personas rp
WHERE rp.round_id = sqlc.arg(source_round_id) AND rp.persona_id = ANY(sqlc.arg(persona_ids)::uuid[])
RETURNING persona_id;

-- name: ListRecheckAffected :many
-- Personas of a round with evidence for an issue that is still open and
-- the bot's to fix (not a test artifact).
SELECT DISTINCT e.persona_id
FROM issue_evidence e
JOIN issues i ON i.id = e.issue_id
WHERE e.round_id = $1 AND i.status = 'open' AND i.cause <> 'test_artifact';

-- name: CreateRuns :many
-- One run per pinned persona and repeat.
INSERT INTO runs (round_id, persona_id, repeat_index)
SELECT rp.round_id, rp.persona_id, g
FROM round_personas rp
CROSS JOIN generate_series(1, sqlc.arg(repeats)::int) AS g
WHERE rp.round_id = sqlc.arg(round_id)
RETURNING id;

-- name: ListRounds :many
SELECT sqlc.embed(r),
    count(ru.id) FILTER (WHERE ru.status = 'queued')::int    AS queued,
    count(ru.id) FILTER (WHERE ru.status = 'running')::int   AS running,
    count(ru.id) FILTER (WHERE ru.status = 'done')::int      AS done,
    count(ru.id) FILTER (WHERE ru.status = 'failed')::int    AS failed,
    count(ru.id) FILTER (WHERE ru.status = 'cancelled')::int AS cancelled,
    count(ru.id)::int AS total,
    (SELECT b.persona_id FROM round_personas b WHERE b.round_id = r.id AND b.baseline LIMIT 1)::uuid AS baseline_persona_id,
    coalesce((SELECT o.label FROM rounds o WHERE o.id = r.recheck_of), '')::text AS recheck_of_label
FROM rounds r
LEFT JOIN runs ru ON ru.round_id = r.id
WHERE r.project_id = $1
GROUP BY r.id
ORDER BY r.created_at DESC, r.id;

-- name: GetRound :one
SELECT sqlc.embed(r),
    count(ru.id) FILTER (WHERE ru.status = 'queued')::int    AS queued,
    count(ru.id) FILTER (WHERE ru.status = 'running')::int   AS running,
    count(ru.id) FILTER (WHERE ru.status = 'done')::int      AS done,
    count(ru.id) FILTER (WHERE ru.status = 'failed')::int    AS failed,
    count(ru.id) FILTER (WHERE ru.status = 'cancelled')::int AS cancelled,
    count(ru.id)::int AS total,
    (SELECT b.persona_id FROM round_personas b WHERE b.round_id = r.id AND b.baseline LIMIT 1)::uuid AS baseline_persona_id,
    coalesce((SELECT o.label FROM rounds o WHERE o.id = r.recheck_of), '')::text AS recheck_of_label
FROM rounds r
LEFT JOIN runs ru ON ru.round_id = r.id
WHERE r.project_id = $1 AND r.id = $2
GROUP BY r.id;

-- name: ListRunSummaries :many
SELECT ru.id, ru.persona_id, p.archetype, p.name AS persona_name, v.face_spec,
    ru.repeat_index, ru.status, jsonb_array_length(ru.transcript)::int AS turns,
    ru.input_tokens, ru.output_tokens, ru.error, ru.started_at, ru.finished_at
FROM runs ru
JOIN personas p ON p.id = ru.persona_id
JOIN round_personas rp ON rp.round_id = ru.round_id AND rp.persona_id = ru.persona_id
JOIN persona_versions v ON v.persona_id = rp.persona_id AND v.version = rp.persona_version
WHERE ru.round_id = $1
ORDER BY p.created_at, p.id, ru.repeat_index;

-- name: GetRunInProject :one
SELECT sqlc.embed(ru), p.archetype, p.name AS persona_name, v.face_spec
FROM runs ru
JOIN rounds r ON r.id = ru.round_id
JOIN personas p ON p.id = ru.persona_id
JOIN round_personas rp ON rp.round_id = ru.round_id AND rp.persona_id = ru.persona_id
JOIN persona_versions v ON v.persona_id = rp.persona_id AND v.version = rp.persona_version
WHERE r.project_id = $1 AND ru.id = $2;

-- name: CancelRoundRuns :exec
UPDATE runs SET status = 'cancelled', finished_at = now()
WHERE round_id = $1 AND status IN ('queued', 'running');

-- name: CancelRound :exec
UPDATE rounds SET status = 'cancelled', finished_at = now()
WHERE id = $1 AND status IN ('pending', 'running');

-- name: RequeueRun :one
-- Retry: only finished-badly runs go back in the queue, with a clean slate.
UPDATE runs SET status = 'queued', transcript = '[]', input_tokens = 0, output_tokens = 0,
    cost_microusd = 0, error = NULL, started_at = NULL, finished_at = NULL
WHERE id = $1 AND status IN ('failed', 'cancelled')
RETURNING *;

-- name: RequeueInterruptedRun :execrows
-- A run cut off by a worker shutdown (a deploy) goes back in the queue with a
-- clean slate, to start again on the next worker. No row if it isn't running.
UPDATE runs SET status = 'queued', transcript = '[]', input_tokens = 0, output_tokens = 0,
    cost_microusd = 0, error = NULL, started_at = NULL, finished_at = NULL
WHERE id = $1 AND status = 'running';

-- name: ReopenRound :exec
UPDATE rounds SET status = 'running', finished_at = NULL
WHERE id = $1 AND status IN ('scoring', 'done', 'failed', 'cancelled');

-- name: GetRunForWork :one
SELECT ru.id, ru.round_id, ru.repeat_index, r.caller, r.max_turns,
    pr.name AS project_name, pr.bot_config, pr.workspace_id, pr.id AS project_id,
    p.archetype, p.name AS persona_name, v.brief, v.expected, v.unknown_terms
FROM runs ru
JOIN rounds r ON r.id = ru.round_id
JOIN projects pr ON pr.id = r.project_id
JOIN personas p ON p.id = ru.persona_id
JOIN round_personas rp ON rp.round_id = ru.round_id AND rp.persona_id = ru.persona_id
JOIN persona_versions v ON v.persona_id = rp.persona_id AND v.version = rp.persona_version
WHERE ru.id = $1;

-- name: StartRun :execrows
-- No row when the run was cancelled (or already taken) before the job ran.
UPDATE runs SET status = 'running', started_at = now()
WHERE id = $1 AND status = 'queued';

-- name: SaveRunTranscript :execrows
-- No row once the run has been cancelled: the worker stops.
UPDATE runs SET transcript = $2
WHERE id = $1 AND status = 'running';

-- name: FinishRun :exec
UPDATE runs SET status = $2, transcript = $3, input_tokens = $4, output_tokens = $5,
    error = $6, finished_at = now()
WHERE id = $1 AND status = 'running';

-- name: MarkRoundRunning :exec
UPDATE rounds SET status = 'running', started_at = coalesce(started_at, now())
WHERE id = $1 AND status = 'pending';

-- name: FinishRoundIfDone :one
-- Once no run is queued or running: failed if every run failed, done for a
-- round without a validator, else scoring. No row unless this call moved the
-- round, so exactly one caller enqueues the score jobs.
UPDATE rounds AS rd SET
    status = nx.next,
    finished_at = CASE WHEN nx.next = 'scoring' THEN NULL ELSE now() END
FROM (
    SELECT CASE
        WHEN NOT EXISTS (SELECT 1 FROM runs x WHERE x.round_id = sqlc.arg(round_id) AND x.status <> 'failed') THEN 'failed'
        WHEN (SELECT y.validator FROM rounds y WHERE y.id = sqlc.arg(round_id)) = '{}'::jsonb THEN 'done'
        ELSE 'scoring'
    END AS next
) AS nx
WHERE rd.id = sqlc.arg(round_id) AND rd.status IN ('pending', 'running')
  AND NOT EXISTS (SELECT 1 FROM runs z WHERE z.round_id = rd.id AND z.status IN ('queued', 'running'))
RETURNING rd.status;
