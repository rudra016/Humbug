---
id: HB-37
title: 'Gemini 429s: per-provider concurrency, honour retry delay, clear quota errors'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:14Z'
updated_date: '2026-12-05T12:58:14Z'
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
- [x] #1 A 3x3 round with a gemini validator stays under a configured request rate
- [x] #2 retryDelay honoured; hard quota errors are clear and not retried
- [x] #3 Tests with a fake 429 server; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
A live call to gemini-3.5-flash-lite succeeded on 2026-12-05 (the key's quota had recovered), so the owner's 429s were per-minute rate limits hit by parallel scoring, not a dead key. llm: parseError reads Gemini RetryInfo.retryDelay, Gemini PerDay QuotaFailure and OpenAI insufficient_quota; server-requested waits honoured up to 60s (longer: give up); out-of-quota keys are APIError{Quota: true}, match llm.ErrQuota, aren't retried. llm.Limit caps calls per key in-process; jobs.loadModel limits per workspace+provider from LLM_CONCURRENCY (defaults anthropic=8, openai=8, gemini=2; in .env.example), 4 retries. Gemini default caller/validator model gemini-3.5-flash-lite (verified live). Cap is per worker process. Restarted api and worker.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Gemini scoring no longer bursts past rate limits: per-workspace, per-provider concurrency caps (gemini 2), Gemini's retry delay honoured, hard quota errors clear and not retried, and a default Gemini model that works for new users. Verified with fake-server tests, -race, make check, one live Gemini call, and restarts of api and worker.
<!-- SECTION:FINAL_SUMMARY:END -->
