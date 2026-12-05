-- name: ListPersonas :many
-- Each persona with its current version.
SELECT sqlc.embed(p), sqlc.embed(v)
FROM personas p
JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
WHERE p.project_id = $1
ORDER BY p.created_at, p.id;

-- name: GetPersona :one
SELECT sqlc.embed(p), sqlc.embed(v)
FROM personas p
JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
WHERE p.project_id = $1 AND p.id = $2;

-- name: LockPersonaVersion :one
-- The current version, locking the persona row so two edits can't both make
-- version N+1.
SELECT v.*
FROM personas p
JOIN persona_versions v ON v.persona_id = p.id AND v.version = p.current_version
WHERE p.project_id = $1 AND p.id = $2
FOR UPDATE OF p;

-- name: CreatePersona :one
-- clock_timestamp, not now(): personas added in one transaction (the starter
-- set) keep their order, which lists and rounds sort by.
INSERT INTO personas (project_id, archetype, name, enabled, created_at, updated_at)
VALUES ($1, $2, $3, $4, clock_timestamp(), clock_timestamp())
RETURNING *;

-- name: CreatePersonaVersion :one
INSERT INTO persona_versions (persona_id, version, brief, expected, traits, unknown_terms, face_spec, source, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdatePersona :exec
UPDATE personas SET
    enabled         = coalesce(sqlc.narg(enabled), enabled),
    name            = coalesce(sqlc.narg(name), name),
    current_version = coalesce(sqlc.narg(current_version), current_version),
    updated_at      = now()
WHERE id = sqlc.arg(id);

-- name: ListPersonaArchetypes :many
SELECT archetype FROM personas WHERE project_id = $1;
