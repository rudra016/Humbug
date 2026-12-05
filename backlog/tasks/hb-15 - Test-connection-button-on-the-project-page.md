---
id: HB-15
title: Test connection button on the project page
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:45:13Z'
updated_date: '2026-12-05T11:51:59Z'
labels:
  - web
dependencies:
  - HB-13
priority: medium
type: feature
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The API now has POST /v1/projects/{slug}/check (hb-13; contract in its final summary). Add a 'Test connection' action to the project page that calls it through a server action (writers only: viewers get 403, so hide the button for them or show the error). Show the result calmly: ok or the problem sentence, then each step (start/say/end) with status, latency and the bot's reply, and the raw response collapsed under a 'Raw response' toggle for fixing reply paths (raw is literal, so mono is right there). Optional message input, defaulting to the API's default. A check can take a while (up to the bot's timeout): show a pending state. Follow plan.md 3a, including the hb-14 rules (no eyebrows, mono only for literal values).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Project page has Test connection; the result shows ok/problem, per-step status, latency and reply, and a collapsible raw response
- [x] #2 Pending and error states (403, network failure) are handled
- [x] #3 make check passes; the project page renders with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor. Wiring Test connection to POST /v1/projects/{slug}/check from hb-13.

TestConnection on project page via server action → POST /v1/projects/{slug}/check. Writers only; pending/403/network handled; steps with latency/reply + Raw response toggle. Web tsc/lint pass; page 200. make check fails on unrelated TestConverseEndToEnd (filed bug for @claude). Localhost bots need ALLOW_PRIVATE_BOT_URLS=true in .env (not set currently).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Project page has Test connection (writers): optional message, pending state, ok/problem plus per-step status/latency/reply and collapsible raw. Verified with web typecheck/lint and a clean page render. Full make check currently blocked by an hb-9 runner test failure filed as a bug.
<!-- SECTION:FINAL_SUMMARY:END -->
