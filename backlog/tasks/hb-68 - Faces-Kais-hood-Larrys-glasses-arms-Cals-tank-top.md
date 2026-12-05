---
id: HB-68
title: 'Faces: Kai''s hood, Larry''s glasses arms, Cal''s tank top'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T15:17:25Z'
updated_date: '2026-12-05T15:18:55Z'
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
- [ ] #1 Face 5 without the fade, still reads as a hooded teen
- [ ] #2 Face 1 glasses have arms to the ears
- [ ] #3 Face 13 wears a tank top (bare shoulders, straps)
- [ ] #4 Prototype regenerated; /dev/faces renders; tsc passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Moving persona poll loop to client; server action only lists.

Reverted mistaken In Progress claim (was editing wrong id while fixing hb-69).
<!-- SECTION:NOTES:END -->
