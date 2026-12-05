---
id: HB-19
title: Live round progress over SSE
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:45Z'
labels:
  - api
dependencies:
  - HB-18
priority: medium
type: feature
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
GET /v1/projects/{slug}/rounds/{id}/events per docs/api.md (Live round progress): round snapshot first, run status changes, new turns, end. Works with fetch streaming (Authorization header); heartbeats; closes when the round finishes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Events and order per docs/api.md
- [ ] #2 Test that streams a round from start to end
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
