---
id: HB-24
title: 'Bug: TestConverseEndToEnd fails in make check'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:51:59Z'
labels:
  - runner
dependencies: []
priority: high
type: bug
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: make check (or go test ./apps/runner/cmd/humbug -run TestConverseEndToEnd). Expected: pass. Actual: FAIL at converse_test.go:110 printing turns map[...] with persona then bot lines. Introduced with hb-9. Blocks make check for other agents.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
