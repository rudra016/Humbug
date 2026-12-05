---
id: HB-16
title: Personas API with versions and a starter set
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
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
- [ ] #1 GET/POST/PATCH personas and POST starter per docs/api.md; editing brief/expected/unknown_terms makes a new version
- [ ] #2 Workspace-scoped, writers only for changes
- [ ] #3 DB-backed handler tests
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
