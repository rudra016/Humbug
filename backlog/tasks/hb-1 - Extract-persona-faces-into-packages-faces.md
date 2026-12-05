---
id: HB-1
title: Extract persona faces into packages/faces
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:58Z'
updated_date: '2026-12-05T11:25:12Z'
labels:
  - faces
  - web
dependencies: []
references:
  - prototypes/persona-faces.html
priority: high
type: feature
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Move the hand-built SVG face system from prototypes/persona-faces.html into a reusable package (packages/faces, npm workspace) with a React component. Port it, don't redesign it (plan.md sections 3 and 13): wobbled Catmull-Rom paths, seeded random, three jitter frames, level of detail per size class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 packages/faces exports <PersonaFace persona=... size=156|72|40 /> for the 4 prototype personas
- [x] #2 Rendering matches the prototype at all three sizes; at 40 px the fine strokes and second pass are dropped
- [x] #3 Hover line boil, cursor-following eyes, blink and per-persona reaction work; motion stops under prefers-reduced-motion
- [x] #4 A dev page at /dev/faces in apps/web shows all 4 personas at all 3 sizes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor. Starting faces package extraction from prototypes/persona-faces.html.

Ported prototypes/persona-faces.html into packages/faces (@humbug/faces). Exports PersonaFace + PERSONA_IDS/getPersona. Wired as npm workspace; apps/web transpilePackages + /dev/faces gallery. Verified: make check; /dev/faces 200; all 4 personas × 3 sizes; hover activates .on (mark/mouth/boil); 40px hides .fn/.p2.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Extracted the locked face system into packages/faces as <PersonaFace persona size />. Faithful port of wobble/Catmull-Rom, hatch fills, three sizes (40px drops fine strokes + second pass), hover boil, eye tracking, blink, per-persona reactions, prefers-reduced-motion. Dev gallery at /dev/faces. Verified with make check and a live /dev/faces load.
<!-- SECTION:FINAL_SUMMARY:END -->
