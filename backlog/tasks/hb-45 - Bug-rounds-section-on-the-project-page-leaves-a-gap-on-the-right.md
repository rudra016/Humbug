---
id: HB-45
title: 'Bug: rounds section on the project page leaves a gap on the right'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T13:05:46Z'
labels:
  - web
dependencies: []
priority: medium
type: bug
ordinal: 45000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On /dashboard/projects/{slug}, the Rounds section still doesn't fill its column: there's empty space on the right (seen after hb-34). Expected: the list spans the column like the other sections, at every width. Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows). Use the lucide-react icons from hb-34 sparingly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rounds section fills its column at desktop and mobile widths
- [ ] #2 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
