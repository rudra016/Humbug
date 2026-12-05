---
id: HB-51
title: 'Bug: a stray worker from an earlier start keeps taking jobs'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T13:55:03Z'
labels:
  - infra
dependencies: []
priority: high
type: bug
ordinal: 51000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: a worker process started at 17:29 (outside the pid file dev.sh tracks) kept running after later dev-restart s=worker calls. It was built before score_persona and analyze existed, so it picked those jobs off the shared default queue and discarded them ("job kind is not registered in the client's Workers bundle"). Seen as round Test 2 stuck in scoring and an analysis stuck queued on support-bot.
Expected: dev.sh status reports, and start/restart refuses or cleans up, any other api/worker/bot process running from this repo (match by cwd, not just by command name, since other repos run go run ./cmd/worker too).
Actual: status showed one healthy worker; the stray was invisible.
Also worth considering: an analysis whose job was discarded stays queued forever and blocks new ones (409).
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
