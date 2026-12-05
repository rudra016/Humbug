---
id: HB-40
title: Platform keys by plan when a workspace has no key
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:15Z'
updated_date: '2026-12-05T13:28:52Z'
labels:
  - api
dependencies: []
priority: medium
type: feature
ordinal: 40000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per plan.md 5a: one key resolver used by caller, validator and analysis: workspace key, else a platform key (env) if the workspace's plan allows, with a per-plan usage cap recorded per call. Plans start as a simple column with a default free plan; billing comes later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rounds run without workspace keys within the plan cap
- [x] #2 Usage recorded per workspace and provider
- [x] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Migration 00006 applied (make migrate); make sqlc; make check; make dev-restart s=api and s=worker; GET /v1/usage returns 401 without a session. No live run on platform keys: .env has no PLATFORM_* keys yet (owner to fill; .env.example documents them). The fake-model tests cover the key choice and metering; the real model clients are unchanged. Follow-up, not in scope: caps count tokens, not cost, so a free workspace could pick an expensive model on a platform key; a per-plan model list or cost-weighted caps would fix that.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
New internal/keys: Resolve picks the workspace's key, else the platform key (PLATFORM_{ANTHROPIC,OPENAI,GEMINI}_API_KEY) while the plan's monthly token allowance lasts (workspaces.plan, default free; PLAN_TOKEN_CAPS, defaults free=300000, pro=5000000). Sources/Problem drive the API's caller, validator and analysis picks with plain messages. Meter records every model call in llm_usage (workspace, provider, model, role, key source, tokens) and stops platform-key calls over the allowance. The workers' loadModel uses both. New GET /v1/usage (plan, allowance, per-provider source, this month's usage). docs/api.md and .env.example updated. Verified with API tests (rounds on platform keys, over-cap 400s, own key uncapped, plan upgrade), a worker test (caller and validator on platform keys, usage rows, cap stops calls), and make check.
<!-- SECTION:FINAL_SUMMARY:END -->
