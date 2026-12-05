---
id: HB-3
title: 'Projects API: create, list and get'
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:17:31Z'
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
- [ ] #1 POST /v1/projects {name, bot_config} creates a project with a unique slug per workspace; viewers get 403
- [ ] #2 GET /v1/projects lists the active workspace's projects; GET /v1/projects/{slug} returns one, 404 across workspaces
- [ ] #3 Requests without an active workspace get 409 with a clear message
- [ ] #4 Handler tests cover role checks and workspace isolation against the local database
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
