---
id: HB-18
title: 'Rounds and runs: create, queue, converse worker, cancel, retry'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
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
- [ ] #1 Create/list/get round, get run, cancel round, retry run per docs/api.md
- [ ] #2 Converse worker runs a run end to end and updates run and round status; cancelled runs stop
- [ ] #3 Tests: handlers against the DB, worker against an httptest bot and a fake caller
- [ ] #4 make dev-restart s=api and s=worker, then a real round completes locally
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
