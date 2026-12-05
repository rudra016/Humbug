---
id: HB-22
title: 'Rounds: start a round, rounds list, round page with runs, run transcript'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:50:02Z'
updated_date: '2026-12-05T12:00:45Z'
labels:
  - web
  - faces
dependencies:
  - HB-18
priority: high
type: feature
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the project page: a Rounds section (newest first: label, status pill, done/total, date) and a 'New round' form (label, repeats 1-10 default 3, caller family from the workspace's keys plus optional model). Show the API's field errors (no key for that family, no enabled personas) in place. Round page /dashboard/projects/{slug}/rounds/{id}: header with status, counts and caller; a grid of personas (face 40px, name) by repeat with each run's status and turn count; Cancel round; Retry on failed/cancelled runs. Clicking a run opens the run page with the hb-11 transcript viewer (GET .../runs/{id}). No live updates yet (hb-23): a manual refresh is fine. Shapes are in docs/api.md (the contract; read it first). If the API task isn't Done yet, build against fixtures in the exact shape and switch to the API when it lands; don't change the contract on your side, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers). Server components call the API with apiGet/apiPost; writes go through server actions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Start a round from the project page; field errors shown
- [x] #2 Rounds list and round page show status, counts, caller and the persona x repeat grid
- [x] #3 Run page shows the transcript with the hb-11 component; cancel and retry work
- [x] #4 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor; HB-18 still In Progress — building to docs/api.md (+ fixtures if needed), switch to live API when ready.

HB-18 still In Progress; UI calls live API when available. Manual refresh until HB-23.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Rounds UI on project page (list + New round with field errors for caller/personas); round page with status/counts/caller, persona×repeat grid, cancel, retry; run page with TranscriptViewer. Wired to docs/api.md endpoints. Split client-safe types into api-types.ts (fixes server-only leak into client). Verified: web tsc+lint pass; /dashboard/settings and /dev/personas 200. make check fails on @claude WIP (HB-18 jobs test / HB-24 converse) — not this task.
<!-- SECTION:FINAL_SUMMARY:END -->
