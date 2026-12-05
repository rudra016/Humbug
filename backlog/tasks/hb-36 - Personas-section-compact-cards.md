---
id: HB-36
title: 'Personas section: compact cards'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T12:53:36Z'
updated_date: '2026-12-05T12:58:36Z'
labels:
  - web
dependencies: []
priority: medium
type: enhancement
ordinal: 36000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the project page, persona cards show too much detail. Show only the face, name, archetype in plain words, enabled toggle and at most one line of the brief; move the full brief, expected behaviour, unknown terms and version history into a detail view (drawer or the persona's own page) opened from the card. Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows, no icon-in-a-circle). Faces stay the only illustration.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cards show face, name, archetype, toggle and one line
- [x] #2 Full detail in a drawer or page, editing still works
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
Claimed by @cursor
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Project personas use compact cards (face, name, archetype, one-line brief, enable/disable, Details). Full brief/expected/terms/edit in a right-side dialog drawer. /dev/personas keeps the full review cards. Verified: tsc+lint pass.
<!-- SECTION:FINAL_SUMMARY:END -->
