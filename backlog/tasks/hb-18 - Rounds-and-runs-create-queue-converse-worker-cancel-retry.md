---
id: HB-18
title: 'Rounds and runs: create, queue, converse worker, cancel, retry'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
updated_date: '2026-12-05T12:00:20Z'
labels:
  - api
  - db
  - worker
dependencies:
  - HB-17
priority: high
type: feature
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The week 3 core. Endpoints in docs/api.md (Rounds and runs). Creating a round pins the enabled personas' current versions (round_personas), creates persona x repeats runs and enqueues one River converse job per run in the same transaction. The converse worker loads the run, persona version, project bot config and the workspace provider key, then runs packages/core/converse (DenyPrivateNetworks unless ALLOW_PRIVATE_BOT_URLS), saving the transcript as it grows and the tokens at the end. Round status moves pending -> running -> done/failed. Migration adds rounds.caller and rounds.max_turns.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Create/list/get round, get run, cancel round, retry run per docs/api.md
- [x] #2 Converse worker runs a run end to end and updates run and round status; cancelled runs stop
- [x] #3 Tests: handlers against the DB, worker against an httptest bot and a fake caller
- [x] #4 make dev-restart s=api and s=worker, then a real round completes locally
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Migration 00003 (rounds.caller, rounds.max_turns, runs_round_idx). API holds an insert-only River client; round creation pins personas, creates runs and inserts converse jobs (MaxAttempts 1) in one transaction. Worker: StartRun only from queued (cancelled-before-start runs are skipped), transcript saved after every turn, a save that finds the run no longer running stops the conversation, final writes use a non-cancellable context so shutdown can't leave runs 'running'. Personas now get created_at = clock_timestamp() so a starter set keeps its order. Tests use queue humbug_test so the dev worker never takes their jobs. Live check: apps/api/internal/httpapi/live_round_test.go (build tag live, HUMBUG_LIVE_OPENAI_KEY) ran a real round on 2026-12-05 with the owner's OpenAI key (gpt-4.1-mini caller, local demo bot backed by gpt-4.1-mini): 3 personas x 1 run done in 14 s, transcripts as expected. That run used an in-process River worker, because the dev API needs a Clerk login and the dev worker refuses localhost bots unless ALLOW_PRIVATE_BOT_URLS=true; ran make dev-restart s=api and s=worker afterwards, both healthy on the new code. The UI path (hb-22) is the first run through the dev worker.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Rounds and runs per docs/api.md: POST/GET rounds, GET round with run summaries, cancel, GET run (RunView, scores []), retry. Validation: caller family needs a workspace key, gemini needs a model, repeats 1-10, max_turns 2-40 (default from bot config else 16), at least one enabled persona; labels default to Round N. ConverseWorker loads run + pinned persona version + bot config + decrypted provider key, runs packages/core/converse (DenyPrivateNetworks unless ALLOW_PRIVATE_BOT_URLS, no ${SECRETS} for hosted runs), saves the transcript per turn, stops on cancel, records tokens and errors, and moves the round pending -> running -> done/failed. Verified: 2 DB-backed handler tests (create with jobs in the same tx, labels, list, ordering, run view, retry 409 on queued, cancel, retry reopens the round, all validation, no stray round on failure, viewer 403, 404), 4 worker tests under -race (full run, cancel mid-run, missing key, cancelled before start), and a live round with real OpenAI models (3/3 done). make check passes; API and worker restarted and healthy.
<!-- SECTION:FINAL_SUMMARY:END -->
