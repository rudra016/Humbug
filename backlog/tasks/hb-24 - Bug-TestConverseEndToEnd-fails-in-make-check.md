---
id: HB-24
title: 'Bug: TestConverseEndToEnd fails in make check'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:51:59Z'
updated_date: '2026-12-05T12:04:26Z'
labels:
  - runner
dependencies: []
priority: high
type: bug
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: make check (or go test ./apps/runner/cmd/humbug -run TestConverseEndToEnd). Expected: pass. Actual: FAIL at converse_test.go:110 printing turns map[...] with persona then bot lines. Introduced with hb-9. Blocks make check for other agents.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Cause: converse.Turn.LatencyMS was int64 with omitempty, so a bot reply under 1ms (fake in-process bot on a fast machine) lost latency_ms entirely and the test's second["latency_ms"] == nil check failed. Flaky, not deterministic: 8/8 passes on my machine before the fix. Fix: LatencyMS is *int64; bot turns always carry it (0 allowed), persona turns never do. Runner printTurn updated. Added TestTurnLatencyJSON. Transcript viewer already handles 0 (shows 0ms). Restarted api and worker.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Fixed the flaky TestConverseEndToEnd: a sub-millisecond bot reply dropped latency_ms from the transcript because of omitempty on an int64. Turn.LatencyMS is now a pointer, so bot turns always record latency (including 0) and persona turns never do. Verified with a new TestTurnLatencyJSON, the converse/runner/jobs/httpapi tests, make check, and restarts of api and worker.
<!-- SECTION:FINAL_SUMMARY:END -->
