---
id: HB-43
title: 'Dashboard: one projects table with a New project modal'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:05:45Z'
updated_date: '2026-12-05T13:09:08Z'
labels:
  - web
dependencies: []
priority: high
type: enhancement
ordinal: 43000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner feedback: the dashboard shows a table and two boxes; reduce it. Keep only the projects table. Put a 'New project' button above the table on the right; it opens a centred modal with the same fields as today's create form (keep its validation and field errors; close on success and show the new project). Remove the Connection card: it was a week-1 API health check for debugging (keep the API-down state as a quiet inline message if the API can't be reached). Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows). Use the lucide-react icons from hb-34 sparingly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dashboard is the table plus a New project button; modal creates projects with errors in place
- [x] #2 No Connection card
- [x] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Claude on HB-38 (api/worker/db); no web collision.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Dashboard is table + New project button opening a centred modal (same name/url fields and validation). Connection card removed; API failures are quiet inline text. Verified: tsc+lint pass; /dashboard 200 in web.log after compile.
<!-- SECTION:FINAL_SUMMARY:END -->
