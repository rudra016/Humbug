---
id: HB-16
title: Personas API with versions and a starter set
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
updated_date: '2026-12-05T11:52:21Z'
labels:
  - api
  - db
dependencies: []
priority: high
type: feature
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week 3 prerequisite: rounds need personas in the database. Endpoints and shapes in docs/api.md (Personas). Migration 00002 adds persona_versions.expected (validators-only text). Starter set: the four archetypes that have faces (non_technical 2, impatient 6, vague_reference 8, adversarial 12, the last disabled), with briefs in the skill's PERSONAS.md style, generic enough for any bot until week 5 generation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET/POST/PATCH personas and POST starter per docs/api.md; editing brief/expected/unknown_terms makes a new version
- [x] #2 Workspace-scoped, writers only for changes
- [x] #3 DB-backed handler tests
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Migration 00002 (persona_versions.expected), applied with make migrate. Face is stored as face_spec {face: N}. Edits lock the persona row so concurrent edits can't both create version N+1. Starter briefs (Walter/non_technical 2, Priya/impatient 6, Dennis/vague_reference 8, Rex/adversarial 12 disabled) live in personas_starter.go. Ran make dev-restart s=api; route answers 401 without a token. docs/api.md Personas section marked as built.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Personas API per docs/api.md: GET/POST /v1/projects/{slug}/personas, POST .../personas/starter (idempotent, four starter archetypes with faces), PATCH .../personas/{id} (enabled/name in place; brief/expected/unknown_terms create a new version, source edited). Validation: archetype slug, face in {2,6,8,12}, name 1-60, brief required up to 8000, terms trimmed/deduped up to 50. Verified with 2 DB-backed handler tests (starter, idempotency, in-place vs versioned edits, term cleaning, validation, viewer 403, other workspace 404, bad/unknown id 404); make check passes.
<!-- SECTION:FINAL_SUMMARY:END -->
