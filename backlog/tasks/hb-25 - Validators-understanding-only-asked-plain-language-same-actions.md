---
id: HB-25
title: 'Validators: understanding, only-asked, plain-language, same-actions'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:34Z'
labels:
  - api
dependencies: []
priority: high
type: feature
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
New package packages/core/validate: the four validators from docs/api.md (Scores), ported from the skill's validator instructions. One llm call per validator with JSON-schema output; prompt versions ('only_asked@1'); input is project name, the persona's full brief and expected behaviour, unknown terms and transcript(s), never another validator's answer. Output maps onto the Score shape (value/verdict, reason, findings with turn/quote/note/severity, actions, runs). Per-run validators plus same_actions over a persona's done runs. Unit tests with a fake model.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Validate(run) returns understanding, only_asked and plain_language scores; SameActions(runs) returns SAME/DIFFERENT with per-run actions
- [ ] #2 Prompts, schemas and prompt versions live in the package; a bad or refused model answer is an error, not a score
- [ ] #3 Unit tests with a fake model; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
