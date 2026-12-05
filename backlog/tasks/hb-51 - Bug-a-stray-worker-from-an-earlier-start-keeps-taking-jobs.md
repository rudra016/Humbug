---
id: HB-51
title: 'Bug: a stray worker from an earlier start keeps taking jobs'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T13:55:03Z'
updated_date: '2026-12-05T15:05:05Z'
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

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dev.sh status lists this repo's api, worker, web and bot processes it isn't tracking, matched by working directory
- [x] #2 start, restart and down stop those strays, both go run and its compiled binary
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
scripts/dev.sh: strays() finds processes running go run ./cmd/api|worker, go run ./apps/demobot, their compiled binaries (under go-build, including ~/Library/Caches/go-build, where newer Go puts them) and .bin/next dev, whose working directory is inside this repo and whose process group isn't one dev.sh tracks. status prints them as STRAY. start (so up and restart) stops strays of that service; down stops all of them. web matches only the next dev parent (its next-server children end with it; a short-lived next-server from another command was a false positive). Root cause confirmed: TERM to go run orphans the compiled binary (ppid 1), which kept taking jobs. Verified: started a worker by hand in apps/api; status listed both the go run and the binary; restart worker stopped both and left one worker; a koi-portfolio next-server elsewhere isn't flagged. make check passes. The stuck queued analysis is split out as hb-66.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
dev.sh now finds and stops api/worker/web/bot processes from this repo that it didn't start (by command plus working directory), including a go run's orphaned binary, which was the real cause. status shows them; start/restart/down clean them up. Verified with a hand-started stray worker.
<!-- SECTION:FINAL_SUMMARY:END -->
