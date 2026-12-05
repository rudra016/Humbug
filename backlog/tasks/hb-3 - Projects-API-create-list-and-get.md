---
id: HB-3
title: 'Projects API: create, list and get'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:19:24Z'
labels:
  - api
  - db
dependencies: []
priority: high
type: feature
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Endpoints under /v1/projects, scoped to the active workspace from the Clerk token. Uses the existing projects table (no migration needed unless a gap is found). Queries via sqlc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 POST /v1/projects {name, bot_config} creates a project with a unique slug per workspace; viewers get 403
- [x] #2 GET /v1/projects lists the active workspace's projects; GET /v1/projects/{slug} returns one, 404 across workspaces
- [x] #3 Requests without an active workspace get 409 with a clear message
- [x] #4 Handler tests cover role checks and workspace isolation against the local database
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Queries in internal/store/queries/projects.sql (sqlc). Handlers in internal/httpapi/projects.go, routes in router.go v1Routes (mountable behind a fake principal for tests). auth.WithPrincipal and Principal.CanWrite added. Slug collisions retry with -2, -3 via ON CONFLICT DO NOTHING. Restarted the API (make dev-restart s=api).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
API contract (all under /v1, Bearer Clerk session token, scoped to the token's active workspace):
- GET /v1/projects -> 200 {projects: [Project]} newest first
- POST /v1/projects {name, bot_config, bot_context?} -> 201 Project. bot_config.type is http | chat_completions (needs absolute http(s) url) | command (needs command). Errors: 400 {error, fields: {name|bot_config|bot_context: msg}}, 403 for viewers.
- GET /v1/projects/{slug} -> 200 Project, 404 if not in the active workspace
- Any of these with no active workspace -> 409 {error}
Project = {id, name, slug, bot_config, bot_context, bot_profile, created_by, created_at, updated_at}. Slug is derived from the name ('Support Bot (EU)' -> support-bot-eu, then -2, -3 on clashes).
Verified: handler tests against local Postgres (create/list/get, duplicate slugs, workspace isolation, viewer 403, no-workspace 409, validation 400s); make check passes; live API returns 401 without a token.
<!-- SECTION:FINAL_SUMMARY:END -->
