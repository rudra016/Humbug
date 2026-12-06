-- Issues (plan.md section 7a). The list queries share one shape: the issue,
-- its evidence count, the personas it hit and the label of the round that
-- last saw it.

-- name: ListIssues :many
SELECT sqlc.embed(i),
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id)::int AS evidence_count,
    (SELECT coalesce(jsonb_agg(x ORDER BY x->>'name'), '[]'::jsonb) FROM (
        SELECT DISTINCT jsonb_build_object('id', p.id, 'archetype', p.archetype, 'name', p.name, 'face', v.face_spec->'face') AS x
        FROM issue_evidence e
        JOIN personas p ON p.id = e.persona_id
        JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
        WHERE e.issue_id = i.id) s)::jsonb AS personas,
    lr.label AS last_round_label
FROM issues i
LEFT JOIN rounds lr ON lr.id = i.last_round_id
WHERE i.project_id = $1 AND (sqlc.narg(status)::text IS NULL OR i.status = sqlc.narg(status)::text)
ORDER BY CASE i.status WHEN 'open' THEN 0 WHEN 'fixed' THEN 1 ELSE 2 END,
    CASE i.severity WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END,
    i.updated_at DESC;

-- name: GetIssue :one
SELECT sqlc.embed(i),
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id)::int AS evidence_count,
    (SELECT coalesce(jsonb_agg(x ORDER BY x->>'name'), '[]'::jsonb) FROM (
        SELECT DISTINCT jsonb_build_object('id', p.id, 'archetype', p.archetype, 'name', p.name, 'face', v.face_spec->'face') AS x
        FROM issue_evidence e
        JOIN personas p ON p.id = e.persona_id
        JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
        WHERE e.issue_id = i.id) s)::jsonb AS personas,
    lr.label AS last_round_label
FROM issues i
LEFT JOIN rounds lr ON lr.id = i.last_round_id
WHERE i.project_id = $1 AND i.id = $2;

-- name: ListRoundIssues :many
-- Issues a round found (it holds evidence for them) or confirmed fixed.
SELECT sqlc.embed(i),
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id)::int AS evidence_count,
    (SELECT coalesce(jsonb_agg(x ORDER BY x->>'name'), '[]'::jsonb) FROM (
        SELECT DISTINCT jsonb_build_object('id', p.id, 'archetype', p.archetype, 'name', p.name, 'face', v.face_spec->'face') AS x
        FROM issue_evidence e
        JOIN personas p ON p.id = e.persona_id
        JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
        WHERE e.issue_id = i.id) s)::jsonb AS personas,
    lr.label AS last_round_label,
    (i.fixed_round_id IS NOT NULL AND i.fixed_round_id = sqlc.arg(round_id)::uuid)::bool AS fixed_here
FROM issues i
LEFT JOIN rounds lr ON lr.id = i.last_round_id
WHERE i.project_id = sqlc.arg(project_id)::uuid
    AND (i.fixed_round_id = sqlc.arg(round_id)::uuid
        OR EXISTS (SELECT 1 FROM issue_evidence e WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(round_id)::uuid))
ORDER BY CASE i.severity WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END, i.created_at;

-- name: ListIssueEvidence :many
-- Newest round first, then persona and turn.
SELECT e.id, e.round_id, e.run_id, e.turn, e.quote, e.note, e.validator,
    ro.label AS round_label, ru.repeat_index,
    p.id AS persona_id, p.archetype, p.name AS persona_name, v.face_spec
FROM issue_evidence e
JOIN rounds ro ON ro.id = e.round_id
LEFT JOIN runs ru ON ru.id = e.run_id
JOIN personas p ON p.id = e.persona_id
JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
WHERE e.issue_id = $1
ORDER BY ro.created_at DESC, p.name, ru.repeat_index, e.turn;

-- name: DismissIssue :execrows
UPDATE issues SET status = 'dismissed', dismissed_reason = $3, status_by = $4, updated_at = now()
WHERE project_id = $1 AND id = $2;

-- name: ReopenIssue :execrows
UPDATE issues SET status = 'open', dismissed_reason = NULL, fixed_round_id = NULL, status_by = $3, updated_at = now()
WHERE project_id = $1 AND id = $2;

-- name: InsertIssue :one
INSERT INTO issues (project_id, title, summary, severity, cause, first_round_id, last_round_id, model, prompt_version)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $8)
RETURNING id;

-- name: InsertIssueEvidence :exec
INSERT INTO issue_evidence (issue_id, round_id, run_id, persona_id, turn, quote, note, validator)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- Triage (jobs/triage.go).

-- name: GetTriageRound :one
SELECT r.status, r.validator, r.label, pr.id AS project_id, pr.name AS project_name,
    pr.workspace_id, pr.bot_profile, pr.bot_context, r.recheck_of,
    (SELECT b.persona_id FROM round_personas b WHERE b.round_id = r.id AND b.baseline LIMIT 1)::uuid AS baseline_persona_id
FROM rounds r
JOIN projects pr ON pr.id = r.project_id
WHERE r.id = $1;

-- name: ListTriagePersonas :many
SELECT p.id, p.name, p.archetype, v.brief, v.expected
FROM round_personas rp
JOIN personas p ON p.id = rp.persona_id
JOIN persona_versions v ON v.persona_id = rp.persona_id AND v.version = rp.persona_version
WHERE rp.round_id = $1
ORDER BY p.created_at, p.id;

-- name: ListTriageRuns :many
SELECT id, persona_id, repeat_index, transcript FROM runs
WHERE round_id = $1 AND status = 'done'
ORDER BY persona_id, repeat_index;

-- name: ListKnownIssues :many
-- Issues a round's problems may match: any status, except ones only this
-- round found (a retriage replaces those). Most recently seen first.
SELECT i.id, i.title, i.summary, i.cause, i.status FROM issues i
WHERE i.project_id = sqlc.arg(project_id)::uuid
  AND (NOT EXISTS (SELECT 1 FROM issue_evidence e WHERE e.issue_id = i.id)
       OR EXISTS (SELECT 1 FROM issue_evidence e WHERE e.issue_id = i.id AND e.round_id <> sqlc.arg(round_id)::uuid))
ORDER BY i.updated_at DESC
LIMIT 30;

-- name: DeleteRoundEvidence :exec
DELETE FROM issue_evidence WHERE round_id = $1;

-- name: DeleteOrphanRoundIssues :exec
-- Open issues a previous triage of this round created and nothing else backs.
DELETE FROM issues i
WHERE i.first_round_id = $1 AND i.status = 'open'
  AND NOT EXISTS (SELECT 1 FROM issue_evidence e WHERE e.issue_id = i.id);

-- name: TouchIssue :exec
-- A round saw a known issue again: it was last seen here, and a fixed issue
-- that came back is open again. Dismissed issues stay dismissed.
UPDATE issues SET last_round_id = sqlc.arg(round_id)::uuid, updated_at = now(),
    status = CASE WHEN status = 'fixed' THEN 'open' ELSE status END,
    fixed_round_id = CASE WHEN status = 'fixed' THEN NULL ELSE fixed_round_id END
WHERE id = sqlc.arg(id)::uuid;

-- name: MarkRoundTriaged :exec
UPDATE rounds SET triaged_at = now(), triage_error = NULL WHERE id = $1;

-- name: SetRoundTriageError :exec
UPDATE rounds SET triage_error = $2 WHERE id = $1;

-- name: GetRoundTriage :one
SELECT status, triaged_at, triage_error FROM rounds WHERE id = $1;

-- name: LockRoundForTriage :one
-- Serializes triage jobs for one round.
SELECT id FROM rounds WHERE id = $1 FOR UPDATE;

-- name: ResetRoundTriage :exec
-- A rescore or a "triage again" makes the round's triage pending.
UPDATE rounds SET triaged_at = NULL, triage_error = NULL WHERE id = $1;

-- Rechecks (plan.md section 7a).

-- name: UnfixRoundIssues :exec
-- Undo the fixes a previous triage of this recheck made.
UPDATE issues SET status = 'open', fixed_round_id = NULL, updated_at = now()
WHERE fixed_round_id = $1 AND status = 'fixed';

-- name: RecheckIssueStats :many
-- For a recheck (round_id) of source_round_id: every issue the source round
-- holds evidence for on a rechecked (not baseline) persona, with run counts
-- over those personas. Hits count distinct runs (a persona-level finding
-- counts once). other_evidence: those personas have evidence for any issue in
-- the recheck, which may be this one under another name.
WITH rechecked AS (
    SELECT rp.persona_id FROM round_personas rp WHERE rp.round_id = sqlc.arg(round_id)::uuid AND NOT rp.baseline
), shown AS (
    SELECT DISTINCT e.issue_id, e.persona_id FROM issue_evidence e
    JOIN rechecked r ON r.persona_id = e.persona_id
    WHERE e.round_id = sqlc.arg(source_round_id)::uuid
)
SELECT i.id, i.status, i.cause,
    (SELECT count(*) FROM runs ru WHERE ru.round_id = sqlc.arg(source_round_id)::uuid AND ru.status = 'done'
        AND ru.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id))::int AS before_runs,
    (SELECT count(DISTINCT coalesce(e.run_id, e.persona_id)) FROM issue_evidence e
        WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(source_round_id)::uuid
        AND e.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id))::int AS before_hits,
    (SELECT count(*) FROM runs ru WHERE ru.round_id = sqlc.arg(round_id)::uuid AND ru.status = 'done'
        AND ru.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id))::int AS after_runs,
    (SELECT count(*) FROM runs ru WHERE ru.round_id = sqlc.arg(round_id)::uuid AND ru.status <> 'done'
        AND ru.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id))::int AS after_unfinished,
    (SELECT count(DISTINCT coalesce(e.run_id, e.persona_id)) FROM issue_evidence e
        WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(round_id)::uuid
        AND e.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id))::int AS after_hits,
    EXISTS (SELECT 1 FROM issue_evidence e WHERE e.round_id = sqlc.arg(round_id)::uuid AND e.issue_id <> i.id
        AND e.persona_id IN (SELECT s.persona_id FROM shown s WHERE s.issue_id = i.id)) AS other_evidence
FROM issues i
WHERE i.id IN (SELECT s.issue_id FROM shown s);

-- name: MarkIssueFixed :exec
UPDATE issues SET status = 'fixed', fixed_round_id = sqlc.arg(round_id)::uuid, updated_at = now()
WHERE id = sqlc.arg(id)::uuid AND status = 'open';

-- name: ListCompareIssues :many
-- Issues either round holds evidence for or that the after round fixed, with
-- the evidence count in each.
SELECT sqlc.embed(i),
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id)::int AS evidence_count,
    (SELECT coalesce(jsonb_agg(x ORDER BY x->>'name'), '[]'::jsonb) FROM (
        SELECT DISTINCT jsonb_build_object('id', p.id, 'archetype', p.archetype, 'name', p.name, 'face', v.face_spec->'face') AS x
        FROM issue_evidence e
        JOIN personas p ON p.id = e.persona_id
        JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
        WHERE e.issue_id = i.id) s)::jsonb AS personas,
    lr.label AS last_round_label,
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(before_id)::uuid)::int AS before_count,
    (SELECT count(*) FROM issue_evidence e WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(after_id)::uuid)::int AS after_count,
    (SELECT coalesce(array_agg(DISTINCT e.persona_id), '{}') FROM issue_evidence e
        WHERE e.issue_id = i.id AND e.round_id = sqlc.arg(before_id)::uuid)::uuid[] AS before_personas
FROM issues i
LEFT JOIN rounds lr ON lr.id = i.last_round_id
WHERE i.project_id = sqlc.arg(project_id)::uuid
    AND (i.fixed_round_id = sqlc.arg(after_id)::uuid
        OR EXISTS (SELECT 1 FROM issue_evidence e WHERE e.issue_id = i.id AND e.round_id IN (sqlc.arg(before_id)::uuid, sqlc.arg(after_id)::uuid)))
ORDER BY CASE i.severity WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END, i.created_at;

-- name: CountUnfinishedRuns :one
SELECT count(*)::int FROM runs WHERE round_id = $1 AND persona_id = $2 AND status <> 'done';
