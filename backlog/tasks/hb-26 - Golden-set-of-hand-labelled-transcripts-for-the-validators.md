---
id: HB-26
title: Golden set of hand-labelled transcripts for the validators
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
labels:
  - api
dependencies:
  - HB-25
priority: high
type: feature
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
packages/core/validate/testdata/golden: about 10 short transcripts (persona brief, expected, unknown terms, 1-3 runs) labelled by hand: understanding, only_asked, plain_language per run and same_actions per persona, covering every verdict. A test behind the golden build tag runs the validators on them with a real model and fails on any verdict mismatch or understanding more than 1 off; make golden runs it (needs a key in the environment, never in make check). Record the result per model in the notes. The owner reviews the labels.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Golden cases cover PASS/FAIL, SAME/DIFFERENT and understanding 1-5 spread
- [ ] #2 make golden runs them and prints a per-case table; it passes on the default validator model
- [ ] #3 README or docs say how to add a case
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
