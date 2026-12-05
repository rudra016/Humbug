---
id: HB-67
title: Lookalike personas get pun full names
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T15:13:19Z'
updated_date: '2026-12-05T15:13:58Z'
labels:
  - faces
  - api
dependencies: []
priority: medium
type: enhancement
ordinal: 67000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner's picks (2026-12-05): the seven lookalike-nod presets get pun full names; the other 19 keep first names only. 1 Larry Wand, 2 Wally Grey, 3 Tommy Steel, 7 Homer Milkwood, 10 Jimi Sierra, 13 Cal Grove, 23 Misty Raven. Face 13 loses its moustache.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 analyze.Library uses the seven names; starter set face 2 is Wally Grey
- [x] #2 A brief only needs the persona's first name
- [x] #3 Face 13 has no moustache in packages/faces and the prototype
- [x] #4 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Names set in analyze.Library and the starter set (face 2 Wally Grey); docs/api.md updated. The brief check now needs only the first name, since the model may write 'You are Larry'. Face 13's moustache stroke removed; prototype regenerated. Verified: Go tests for analyze, jobs and httpapi, make check, face 13 rendered (no moustache), /dev/faces 200, api and worker restarted. Existing projects keep their old names until 'rewrite from profile'.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The seven lookalike presets now carry the owner's pun names (Larry Wand, Wally Grey, Tommy Steel, Homer Milkwood, Jimi Sierra, Cal Grove, Misty Raven); face 13 lost its moustache. Verified with make check and a render.
<!-- SECTION:FINAL_SUMMARY:END -->
