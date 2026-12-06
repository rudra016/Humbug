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
