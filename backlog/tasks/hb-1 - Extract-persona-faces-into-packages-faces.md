---
id: HB-1
title: Extract persona faces into packages/faces
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:58Z'
updated_date: '2026-12-05T11:17:28Z'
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
- [ ] #1 packages/faces exports <PersonaFace persona=... size=156|72|40 /> for the 4 prototype personas
- [ ] #2 Rendering matches the prototype at all three sizes; at 40 px the fine strokes and second pass are dropped
- [ ] #3 Hover line boil, cursor-following eyes, blink and per-persona reaction work; motion stops under prefers-reduced-motion
- [ ] #4 A dev page at /dev/faces in apps/web shows all 4 personas at all 3 sizes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
