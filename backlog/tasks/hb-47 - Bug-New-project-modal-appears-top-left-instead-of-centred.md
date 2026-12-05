---
id: HB-47
title: 'Bug: New project modal appears top-left instead of centred'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:21:30Z'
updated_date: '2026-12-05T13:21:38Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 47000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project form dialogs (create/edit/delete) render at the top-left. Tailwind preflight zeros margin so native dialog centering fails. Centre with fixed + translate (or m-auto).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 New project / edit / delete modals are centred on the viewport
- [x] #2 tsc + lint pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
- [x] #4 Checks for the touched area pass (see AGENTS.md)
- [x] #5 Implementation notes say what changed and how it was verified
- [x] #6 Only this task files committed, message starts with task id
<!-- DOD:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Centred create/edit/delete dialogs with fixed + translate; Tailwind preflight zeros margin so native dialog centering failed. Verified: tsc+lint.
<!-- SECTION:FINAL_SUMMARY:END -->
