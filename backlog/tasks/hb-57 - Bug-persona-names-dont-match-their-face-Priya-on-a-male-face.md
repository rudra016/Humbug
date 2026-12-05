---
id: HB-57
title: 'Bug: persona names don''t match their face (Priya on a male face)'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T14:25:57Z'
updated_date: '2026-12-05T14:33:00Z'
labels:
  - api
  - worker
dependencies: []
priority: high
type: bug
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: open any project's personas. Expected: a persona's name, gender and age fit its face. Actual: the starter set puts Priya on face 6 (square jaw, spiky hair, male look), and the persona generator picks names without looking at the face.
Fix now with the 4 existing faces: give each face a gender and age range, rename the starter persona on face 6, and make generated personas take a name that fits the face they get. The persona library (hb-58) replaces this with fixed presets.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Restarted api and worker (make dev-restart). Existing support-bot data still has Priya on face 6 (created before the fix); left alone. Rename it in the UI, or hb-58's rewrite-from-profile replaces it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Starter set: Priya (face 6, a man aged 38-48) is now Marcus, 44, with he/him in the expected behaviour; Dennis is 47 to fit face 8 (40-50). Generator: jobs picks faces for the requested archetypes first, then analyze.Personas gets each face's Look (gender, age range) in the prompt, so the name, age and pronouns fit; the persona gets that same face. Personas for archetypes that weren't asked for are dropped. Prompt version analyze@2. Faces' looks follow Cursor's packages/faces catalog. Verified: make check; TestStarterPersonasFitTheirFaces (age range and pronouns per face), TestPersonas (Face line in the prompt), jobs tests (faces by archetype).
<!-- SECTION:FINAL_SUMMARY:END -->
