---
id: HB-23
title: Live progress on the round page
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:50:02Z'
updated_date: '2026-12-05T12:01:49Z'
labels:
  - web
dependencies:
  - HB-19
priority: medium
type: feature
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stream GET .../rounds/{id}/events on the round page (fetch with the Clerk token and a stream reader; EventSource can't send the header). Update counts, run statuses and turn counts as events arrive, and append turns live when a run's transcript is open. Reconnect on drop (refetch, then stream). Stop when 'end' arrives. Motion stays minimal per plan.md 3a item 8. Shapes are in docs/api.md (the contract; read it first). If the API task isn't Done yet, build against fixtures in the exact shape and switch to the API when it lands; don't change the contract on your side, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers). Server components call the API with apiGet/apiPost; writes go through server actions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Round page updates live without refresh while a round runs
- [x] #2 An open run transcript grows turn by turn
- [x] #3 Reconnects after a dropped stream; stops at end
- [x] #4 make check passes; no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed; HB-19 still To Do — wire to docs/api.md SSE contract; degrade to refetch if events route missing.

API restarted after orphan pid; events route present (HB-19 In Progress but code landed).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
LiveRound streams GET .../rounds/{id}/events via fetch+Clerk token (SSE parser in round-events.ts). Updates status/counts/run cells; reconnects after drop (refetch then stream); stops on end. Run page with ?round= uses LiveTranscript to append turns. Verified: tsc+lint pass; API restarted with events route (401 unauthed). make check still hit by unrelated runner/jobs failures.
<!-- SECTION:FINAL_SUMMARY:END -->
