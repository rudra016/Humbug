---
id: HB-46
title: 'Round page: declutter'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T13:05:46Z'
labels:
  - web
dependencies: []
priority: high
type: enhancement
ordinal: 46000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner feedback: /dashboard/projects/{slug}/rounds/{id} has a lot going on and doesn't look good. Simplify the hierarchy: a compact header (label, status, caller -> validator, counts, actions Cancel/Rescore as icon buttons with labels); then one primary view: the persona report table (scores per persona) with each persona's runs as small status chips that open the run; issues collapsed per persona, expandable; validator errors in one quiet line with details on demand. Live progress updates the same table rather than adding sections. Remove duplicated information between the run grid and the report. Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows). Use the lucide-react icons from hb-34 sparingly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One primary table; runs, issues and errors reachable without clutter
- [ ] #2 Live updates still work
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
