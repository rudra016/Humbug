---
id: HB-13
title: Connection check endpoint; validate bot_config with packages/core/bot
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:36:00Z'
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
- [ ] #1 POST /v1/projects/{slug}/check returns the CheckResult; private addresses are refused
- [ ] #2 Project create accepts every config bot.New accepts (bar unset secrets) and rejects the rest with a field error
- [ ] #3 Handler tests with an httptest bot
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
