---
id: HB-4
title: 'Projects UI: list and create on the dashboard'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:27:10Z'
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
- [x] #1 Dashboard lists projects (name, adapter type, created date) in a calm table, with an honest empty state
- [x] #2 Create form: name plus bot endpoint URL; validation errors shown inline; redirects to the new project page
- [x] #3 Project page /dashboard/projects/[slug] shows its settings read-only for now
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
hb-3 is Done: the API contract is in hb-3's final summary (npx backlog task hb-3 --plain). Call it from server components through src/lib/api.ts (apiGet); add a POST helper there.

Claimed by @cursor after hb-2. Building projects list/create UI against hb-3 API.

Added apiPost + Project types. Dashboard lists /v1/projects in a table (name, adapter, created) with empty state; CreateProjectForm (name + HTTP URL) via server action with inline field errors and redirect to /dashboard/projects/[slug]; detail page shows read-only settings. make check passes. Full create flow needs a signed-in workspace session.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dashboard lists projects from the hb-3 API and includes a create form (name + bot URL) with inline validation that redirects to /dashboard/projects/[slug]. The project page shows read-only settings. Verified with make check.
<!-- SECTION:FINAL_SUMMARY:END -->
