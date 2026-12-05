---
id: HB-68
title: 'Faces: Kai''s hood, Larry''s glasses arms, Cal''s tank top'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T15:17:25Z'
updated_date: '2026-12-05T15:19:48Z'
labels:
  - faces
dependencies: []
priority: medium
type: bug
ordinal: 68000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner (2026-12-05): face 5 (Kai) hood has a bad fade effect, fix or change the look; face 1 (Larry Wand) glasses need arms to the ears, else the lenses read as eyeballs; face 13 (Cal Grove) should wear a tank top, ours reads as a t-shirt.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Face 5 without the fade, still reads as a hooded teen
- [x] #2 Face 1 glasses have arms to the ears
- [x] #3 Face 13 wears a tank top (bare shoulders, straps)
- [x] #4 Prototype regenerated; /dev/faces renders; tsc passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Moving persona poll loop to client; server action only lists.

Reverted mistaken In Progress claim (was editing wrong id while fixing hb-69).

Face 5: the old hood was a bell-shaped fill that spilled past its outline, with a second blue cap over it round the face (the fade). Now one hood fill behind the head that follows it, open at the neck, its outer edge as a line, the rim round the face as a line, the fringe under it, and hoodie strings. Face 1: lenses() takes an optional earX; Larry's glasses have arms back to the side of the head. Face 13: tankTorso redrawn as a tank top (bare shoulders, narrow straps, deep armholes, scoop neck); only face 13 uses it. Verified: rendered 1, 5, 13 at 460px and card size next to 3, 4, 10, 12, 19; make check passes; /dev/faces 200. Note: this task file was first committed inside Cursor's hb-69 commit (bf258de).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Kai's hood redrawn without the fade, Larry's glasses got arms, Cal wears a real tank top. Verified by render, make check and /dev/faces.
<!-- SECTION:FINAL_SUMMARY:END -->
