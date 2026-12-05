---
id: HB-42
title: 'Projects API: edit and delete'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T13:05:44Z'
labels:
  - api
  - db
dependencies: []
priority: high
type: feature
ordinal: 42000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per docs/api.md (Projects): PATCH /projects/{slug} (name, bot_config, bot_context; writers; same validation as create) and DELETE /projects/{slug} (owner/admin; 409 while a round is running or scoring; cascades).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 PATCH and DELETE match docs/api.md with handler tests
- [ ] #2 make check passes; API restarted
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
