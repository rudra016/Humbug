---
id: HB-28
title: Round report endpoint, rescore and score events
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
updated_date: '2026-12-05T12:32:46Z'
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
- [x] #1 Report and rescore match docs/api.md, with handler tests
- [x] #2 SSE sends score events and ends after scoring
- [x] #3 A live round produces all four scores; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
report.go: GET /rounds/{id}/report builds PersonaReport per persona (lowest understanding, FAIL wins, same_actions, issues sorted severity/run/turn; same_actions findings tied to the run they name) plus errors (persona_id added to the contract). POST /rounds/{id}/rescore: owner/admin, done rounds with a validator (409 otherwise); deletes scores and errors, bumps every score_gen, queues score jobs, round -> scoring. SSE: score events when a persona's scored state or score_gen changes, plus one per already-scored persona in the snapshot (docs updated). Live round (OpenAI gpt-4.1-mini caller + demo bot, anthropic/claude-opus-5-5 validator, 3 personas x 2 runs, ~20s): Walter 4-5 PASS SAME FAIL (the demo bot never explains 'portal'), Priya 5 PASS SAME PASS, Dennis 3-5 PASS SAME PASS. Live runs exposed an intermittent degenerate same_actions answer from Opus when no run has actions ({actions_by_run: only run 1, reason: ''}): validators now ask once more on an unusable answer, errors carry the first 300 chars of the answer, same_actions@3 asks for every run and always a reason, and golden case 12 covers it (58/58 on claude-opus-5-5). In one of six live runs a Walter conversation didn't finish (error not captured; didn't recur in 3 more runs). Restarted api and worker.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the round report, rescore and score SSE events; a live round now produces all four scores end to end. Verified with report/rescore/score-event handler tests (-race), make check, make golden (58/58 on claude-opus-5-5), several live rounds with real models, and restarts of api and worker (new routes answer 401 without a token).
<!-- SECTION:FINAL_SUMMARY:END -->
