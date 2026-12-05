---
id: HB-27
title: 'Scoring in rounds: validator model, scoring jobs, scores on runs'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
labels:
  - api
  - db
  - worker
dependencies:
  - HB-25
priority: high
type: feature
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per docs/api.md (Rounds, Scores). Migration: rounds.validator jsonb, round_personas.scored_at. POST rounds takes validator {family, model?}, defaults to another family with a key, and refuses the caller's family (llm.CheckSeparation). When a round's runs have all finished it goes to scoring and enqueues one score_persona job per persona (validators per run, same_actions, store scores with model, prompt version, raw); when every persona is scored the round is done. Retrying a run in a scoring/done round clears that persona's scores and scores it again. GET run returns its scores and the persona's same_actions score.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Round with a validator: done runs are scored and the round ends done; validator errors don't block the round
- [ ] #2 Same-family validator and one-key workspaces get 400 fields.validator
- [ ] #3 Retry after scoring rescores that persona; worker tests cover it; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
