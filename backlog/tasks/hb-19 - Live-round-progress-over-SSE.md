---
id: HB-19
title: Live round progress over SSE
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:45Z'
updated_date: '2026-12-05T12:03:19Z'
labels:
  - api
dependencies:
  - HB-18
priority: medium
type: feature
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
GET /v1/projects/{slug}/rounds/{id}/events per docs/api.md (Live round progress): round snapshot first, run status changes, new turns, end. Works with fetch streaming (Authorization header); heartbeats; closes when the round finishes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Events and order per docs/api.md
- [x] #2 Test that streams a round from start to end
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
events.go: GET /projects/{slug}/rounds/{id}/events. Snapshot (round, then a run event per run), then a DB poll every second: new turns (by index), changed runs, round on status/count change; ': ping' every 15s; end + close when the round finishes; 1h stream cap. A retried run restarts its turn index at 0. Restarted the API (make dev-restart s=api); the route answers 401 without a token.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the SSE progress stream (apps/api/internal/httpapi/events.go) and dropped the hb-19 marker in docs/api.md. Verified with events_test.go (a goroutine moves a round through the DB while the stream watches; checks event order, sequential turn indices, turn-before-done, end last, and the immediate end for a finished round; passes under -race), make check, and a curl against the restarted API.
<!-- SECTION:FINAL_SUMMARY:END -->
