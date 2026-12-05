---
id: HB-27
title: 'Scoring in rounds: validator model, scoring jobs, scores on runs'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
updated_date: '2026-12-05T12:24:16Z'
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
- [x] #1 Round with a validator: done runs are scored and the round ends done; validator errors don't block the round
- [x] #2 Same-family validator and one-key workspaces get 400 fields.validator
- [x] #3 Retry after scoring rescores that persona; worker tests cover it; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Migration 00004_scoring: rounds.validator, round_personas.scored_at + score_gen, unique score indexes, score_errors. FinishRoundIfDone now returns the new status (row only for the caller that moved it): failed / done (no validator, old rounds) / scoring; the converse worker then queues one score_persona job per unscored persona in the same tx (River client from the job context; ConverseWorker.Jobs is a test fallback, avoiding rivertest and its testify/goleak deps). ScoreWorker: validators per done run (3 runs at a time) plus same_actions for 2+ runs; validator failures go to score_errors; replaces the persona's scores in one tx that commits only if score_gen still matches and none of its runs is queued/running (stale jobs after a retry are discarded); last persona moves the round to done. POST rounds picks the validator (explicit, or first other family with a key: anthropic claude-opus-5-5, openai gpt-4.1); same family or one key -> 400 fields.validator. Round JSON has validator. GET run returns its scores + the persona's same_actions. Retry clears the persona's scores and bumps score_gen. validate.Evidence.Actions is omitzero so only_asked keeps actions: []. Ran make migrate + make sqlc; restarted api and worker (make dev-restart).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Rounds are now scored: validator choice with the different-family rule, a score_persona job per persona after the last run, scores and validator errors stored, round scoring -> done, scores on the run view, and retry rescoring safely. Verified with worker tests (full run to done, no-validator round, validator error, missing key, stale job after reset, same_actions over 2 runs with a failed run skipped), API tests (validator default/explicit/one-key, run scores, retry reset), -race, make check, and restarts of api and worker.
<!-- SECTION:FINAL_SUMMARY:END -->
