---
id: HB-15
title: Test connection button on the project page
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:45:13Z'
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
- [ ] #1 Project page has Test connection; the result shows ok/problem, per-step status, latency and reply, and a collapsible raw response
- [ ] #2 Pending and error states (403, network failure) are handled
- [ ] #3 make check passes; the project page renders with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
