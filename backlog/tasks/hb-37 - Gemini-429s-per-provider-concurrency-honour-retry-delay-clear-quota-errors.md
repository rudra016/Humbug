---
id: HB-37
title: 'Gemini 429s: per-provider concurrency, honour retry delay, clear quota errors'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:14Z'
labels:
  - api
  - worker
dependencies: []
priority: high
type: bug
ordinal: 37000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner sees 429 'You exceeded your current quota' with Gemini as validator. Causes on our side: a round scores up to 3 runs x 3 validators per persona at once, and personas in parallel, which exceeds free-tier per-minute limits; the Gemini client doesn't read the retryDelay in Google's 429 body. Fix: a per-workspace, per-provider concurrency limit for validator and caller calls (configurable, low for gemini); parse Gemini's RetryInfo retryDelay and wait it out within the retry budget; when the 429 is a hard quota (daily/billing), stop retrying and record a plain error ('Your Gemini key is out of quota; check billing or pick another validator'). Also give gemini a default validator/caller model that exists for new users, verified with one live call. Note: some of this key's quota was used by golden runs on 2026-12-05.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A 3x3 round with a gemini validator stays under a configured request rate
- [ ] #2 retryDelay honoured; hard quota errors are clear and not retried
- [ ] #3 Tests with a fake 429 server; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
