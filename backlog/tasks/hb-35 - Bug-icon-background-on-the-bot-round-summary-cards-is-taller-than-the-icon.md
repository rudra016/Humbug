---
id: HB-35
title: 'Bug: icon background on the bot/round summary cards is taller than the icon'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T12:53:36Z'
labels:
  - web
dependencies: []
priority: medium
type: bug
ordinal: 35000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The cards that show the bot's icon with its name, repeats and turns: the icon's background box has extra height (it stretches with the card instead of hugging the icon). Expected: a fixed square sized to the icon, vertically centred with the text (e.g. shrink-0 and self-center/items-center instead of stretch). Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows, no icon-in-a-circle). Faces stay the only illustration.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Icon box is a fixed square, aligned with the text, at all widths
- [ ] #2 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
