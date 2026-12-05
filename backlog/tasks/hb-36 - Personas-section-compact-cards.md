---
id: HB-36
title: 'Personas section: compact cards'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T12:53:36Z'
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
- [ ] #1 Cards show face, name, archetype, toggle and one line
- [ ] #2 Full detail in a drawer or page, editing still works
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
