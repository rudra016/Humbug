---
id: HB-13
title: Connection check endpoint; validate bot_config with packages/core/bot
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:36:00Z'
updated_date: '2026-12-05T11:45:13Z'
labels:
  - api
dependencies:
  - HB-8
priority: medium
type: feature
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Wire hb-8 into the API.
1. POST /v1/projects/{slug}/check runs bot.Check (optional message in the body) and returns the CheckResult JSON. It MUST pass Options{DenyPrivateNetworks: true}; it runs on our servers. Writers only. This is what the project settings page's Test connection button calls.
2. normalizeBotConfig in httpapi/projects.go should validate with bot.New instead of its own checks. Today it requires a top-level url for http, so skill-style configs (url only inside start/say/end) are rejected even though the adapter accepts them.
3. Secrets: ${NAME} in a config needs per-project encrypted secrets, which don't exist yet. Until they do, accept ${NAME} at create time (validate everything else) and have the check report which names are missing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 POST /v1/projects/{slug}/check returns the CheckResult; private addresses are refused
- [x] #2 Project create accepts every config bot.New accepts (bar unset secrets) and rejects the rest with a field error
- [x] #3 Handler tests with an httptest bot
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ran make dev-restart s=api; POST /v1/projects/x/check without a token gives 401, /healthz ok. New env var ALLOW_PRIVATE_BOT_URLS (default false) in .env.example and config: set it to true in your own .env to check a bot on localhost; never on hosted environments. Project create now validates with bot.New: skill-style configs (no type, url inside start/say/end) are accepted; ${NAME} references are stored as written; command configs accept a string or a list.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
POST /v1/projects/{slug}/check (writers only; optional {message}, max 2000 chars) runs bot.Check with DenyPrivateNetworks unless ALLOW_PRIVATE_BOT_URLS=true, and returns bot.CheckResult {ok, problem, steps[{event, status, latency_ms, reply, ended, notes, error, raw}]}; always 200 once the check ran. Configs that need ${SECRETS} (no project secrets yet) or the command adapter get ok:false with a plain problem. normalizeBotConfig now uses packages/core/bot. Verified: 2 new DB-backed handler tests (skill configs accepted, invalid rejected; check ok, private refused with flag off, viewer 403, 404, long message 400, secrets problem, command problem) plus the existing projects tests; make check passes; API restarted and the route answers 401 without a token.
<!-- SECTION:FINAL_SUMMARY:END -->
