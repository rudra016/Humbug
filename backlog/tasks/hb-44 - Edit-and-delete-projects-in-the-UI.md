---
id: HB-44
title: Edit and delete projects in the UI
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T13:05:45Z'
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
- [ ] #1 Edit and delete from the table and the project page
- [ ] #2 Delete confirms; 403/409 shown plainly
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
