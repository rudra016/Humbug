---
id: HB-59
title: 'Faces: draw the 26-persona library, with 7 lookalike nods'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:25:57Z'
updated_date: '2026-12-05T14:31:10Z'
labels:
  - faces
dependencies: []
priority: high
type: feature
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner approved new faces (2026-12-05), extending prototypes/persona-faces.html in the same style. hb-58 defines 26 presets, two per archetype, mixed gender and ages. Each face needs a stated gender and age range so names stay consistent (no more Priya on a male face).
Lookalikes, as a subtle nod: signature traits only (hair, glasses, facial hair, clothing), drawn in our own style. Never name the character in the app or the code, and use no logos. The persona speaks only as its brief says.
- Walter White: bald, glasses, goatee. Replaces today's Walter (face 2); non_technical.
- Tony Stark: styled goatee, swept hair; impatient.
- Harry Potter: round glasses, messy dark hair, forehead scar; cooperative.
- CJ (GTA San Andreas): shaved head, thin moustache, white tank top; fix_didnt_work.
- Homelander: blond side-part, caped collar; adversarial.
- John Cena: buzz cut, cap and wristband; vague_reference.
- Wednesday Addams: two braids, dark collared dress; questions_only.
The archetype for each is a proposal: confirm with the owner. Coordinate the preset list with @claude on hb-58.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 26 faces in the persona-faces style, each with gender and age range
- [x] #2 The 7 lookalikes read as nods, not copies; no names or logos
- [x] #3 prototypes/persona-faces.html and packages/faces updated; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Claude on HB-52 (api/worker); faces label only, no collision. Will define 26 face library + 7 lookalike nods in prototype and packages/faces; coordinate ids with hb-58.

Drew 26 faces (ids 1–26; kept 2/6/8/12). FACE_CATALOG gender/age/archetype/reaction; builders for torsos/accessories; lookalike traits only (no character names). Prototype regenerated from PERSONAS; /dev/faces shows all 26×3 sizes. Reactions via data-reaction.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
26-face library in packages/faces + prototypes/persona-faces.html. Each face has gender and age range; 7 lookalike nods via traits only. Verified: make check; /dev/faces 200.
<!-- SECTION:FINAL_SUMMARY:END -->
