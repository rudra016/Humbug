---
id: HB-57
title: 'Bug: persona names don''t match their face (Priya on a male face)'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T14:25:57Z'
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
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
