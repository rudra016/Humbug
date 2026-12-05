---
id: HB-20
title: Personas tab on the project page, wired to the API
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:50:01Z'
labels:
  - web
  - faces
dependencies:
  - HB-16
priority: high
type: feature
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Turn the hb-12 persona review cards into the project's Personas section, backed by GET/POST/PATCH /v1/projects/{slug}/personas. Empty project: an honest empty state with an 'Add starter personas' action (POST .../personas/starter). Enable/disable and brief edits save through PATCH (an edit bumps the shown version). Show expected (validators only) as its own clearly labelled field, separate from the brief. Viewers see everything read-only. Shapes are in docs/api.md (the contract; read it first). If the API task isn't Done yet, build against fixtures in the exact shape and switch to the API when it lands; don't change the contract on your side, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers). Server components call the API with apiGet/apiPost; writes go through server actions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Project page lists personas from the API; starter set can be added from the empty state
- [ ] #2 Enable/disable and edits persist via PATCH and survive a reload; versions shown
- [ ] #3 Viewer is read-only; errors and pending states handled
- [ ] #4 make check passes; page renders with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
