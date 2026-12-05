---
id: HB-4
title: 'Projects UI: list and create on the dashboard'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:19:24Z'
labels:
  - web
dependencies:
  - HB-3
priority: high
type: feature
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replace the placeholder 'No projects yet' with the real list and a create form, using the Projects API (hb-3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Dashboard lists projects (name, adapter type, created date) in a calm table, with an honest empty state
- [ ] #2 Create form: name plus bot endpoint URL; validation errors shown inline; redirects to the new project page
- [ ] #3 Project page /dashboard/projects/[slug] shows its settings read-only for now
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
hb-3 is Done: the API contract is in hb-3's final summary (npx backlog task hb-3 --plain). Call it from server components through src/lib/api.ts (apiGet); add a POST helper there.
<!-- SECTION:NOTES:END -->
