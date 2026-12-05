---
id: HB-6
title: 'Go module paths: github.com/rudra016/humbug plus a shared module'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:10Z'
updated_date: '2026-12-05T11:17:30Z'
labels:
  - infra
  - api
  - runner
dependencies: []
priority: medium
type: chore
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The open-source runner must be go-installable and share code (LLM layer, adapters, jobs) with the API. Rename modules humbug/api and humbug/runner to github.com/rudra016/humbug/... and add a shared package both can import. Do this before hb-7 and hb-8 so there is no big rename later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 go.work, go.mod files and imports updated; make check passes
- [ ] #2 A shared Go module (e.g. packages/core) exists and is imported by both apps
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
