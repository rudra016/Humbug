---
id: HB-28
title: Round report endpoint, rescore and score events
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
labels:
  - api
dependencies:
  - HB-27
priority: medium
type: feature
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per docs/api.md: GET /rounds/{id}/report (PersonaReport per persona: lowest understanding, any FAIL, same_actions, issues high first, errors), POST /rounds/{id}/rescore (owner/admin, done rounds), and the score SSE event. Verify a live round end to end with real models (OpenAI caller, other-family validator, keys per the llm-keys-source note) and paste the report into the notes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Report and rescore match docs/api.md, with handler tests
- [ ] #2 SSE sends score events and ends after scoring
- [ ] #3 A live round produces all four scores; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
