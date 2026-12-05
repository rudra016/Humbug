---
id: HB-44
title: Edit and delete projects in the UI
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:05:45Z'
updated_date: '2026-12-05T13:10:28Z'
labels:
  - web
dependencies:
  - HB-42
priority: high
type: feature
ordinal: 44000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Projects table rows get edit and delete icon buttons (lucide, with accessible labels). Edit opens the same modal as New project, prefilled (PATCH /projects/{slug}); delete asks for confirmation naming the project and what goes with it, then DELETE /projects/{slug}; show the API's 409 ('a round is running') plainly. Also an edit action on the project page header. Contract: docs/api.md (Projects); build against it if hb-42 isn't Done; don't change it, ask @claude. Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows). Use the lucide-react icons from hb-34 sparingly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Edit and delete from the table and the project page
- [x] #2 Delete confirms; 403/409 shown plainly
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
Claimed after HB-43. Depends on HB-42 (Done). Claude still on HB-38 (api/worker/db); web-only, no collision.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Table and project header have edit (shared modal, PATCH) and delete (confirm dialog, DELETE). 403/409 surface as the API error text. Roles: writers edit, owner/admin delete. Verified: tsc+lint; /dashboard and project page 200 in web.log.
<!-- SECTION:FINAL_SUMMARY:END -->
