---
id: HB-58
title: 'Persona library: 26 presets with a fixed face, gender and age'
status: In Progress
assignee:
  - '@claude'
created_date: '2026-12-05T14:25:57Z'
updated_date: '2026-12-05T14:53:38Z'
labels:
  - api
  - worker
dependencies:
  - HB-57
priority: high
type: feature
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner (2026-12-05): a library of personas the analysis picks from per project, then rewrites the briefs for that bot.
- 26 presets, two per archetype (mixed gender and ages). Each has an id, archetype, name, gender, age, face id and short look notes; name, gender, age and face never change per project.
- The analysis agent picks presets that fit the profile's archetypes and rewrites only the brief, expected behaviour and unknown terms for the bot. The brief's tone comes from the archetype, never from a lookalike's character.
- Lookalike presets (hb-59) are ordinary presets with a face that nods to a character; nothing in the brief or code names the character.
- New endpoints: list the library; add a preset to a project (brief rewritten from the profile); rewrite a project's personas from its latest profile (new versions, source generated). The last one makes analysis useful for existing projects such as support-bot.
- Until hb-59 lands, presets without their face drawn use the nearest existing face.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 26 presets with fixed name, gender, age and face
- [ ] #2 New projects get presets picked and briefs rewritten from the profile
- [ ] #3 Existing projects can add presets and rewrite personas from the profile
- [ ] #4 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Owner (2026-12-05): refine the 26 faces in this task (hb-59's drawing had hair floating above heads, the head outline showing through hair, and women's faces reading as boys). Done:
- New packages/faces/src/hair.ts: the face is a skin fill plus its outline below the hair; hair caps follow the head's own contour; long hair is a fill behind the face with only its visible edges drawn.
- Faces 6, 8 and 12 restored to the locked originals (hb-59 had redrawn 6 and 8). Face 2 is the Walter White nod (owner's call).
- Tony nod moved to face 3 (two_requests, 38-48); John Cena nod to face 10 (cant_do, 40-48).
- Every female face has hair that reads as hers.
- Character names removed from the code, the prototype and /dev/faces; catalog.ts has nod: true only.
- packages/faces/scripts/prototype.mjs regenerates the prototype's face data from personas.ts.
Verified: tsc for faces and web; /dev/faces loads (200) and renders the same as the prototype at 156, 72 and 40 px (headless Chrome screenshots).
<!-- SECTION:NOTES:END -->
