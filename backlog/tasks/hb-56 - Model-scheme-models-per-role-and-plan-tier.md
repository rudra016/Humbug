---
id: HB-56
title: 'Model scheme: models per role and plan tier'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T14:25:56Z'
updated_date: '2026-12-05T14:40:19Z'
labels:
  - api
  - worker
dependencies: []
priority: high
type: feature
ordinal: 56000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner (2026-12-05): validators must always be a strong model (OpenAI for now). Groq is for local testing and the local demo bot only. Keep one place that says which models each plan tier gets, so premium models can be changed without code changes.
- One model scheme in the API (a Go table plus an optional override file or env): for each plan tier (free, pro, later premium) and role (caller, validator, analysis), the allowed families and models and the default.
- Validators: strong models only. Default openai gpt-4.1; groq and other small models are never offered as validators except in local dev.
- Analysis default: openai gpt-4.1-mini (absorbs hb-54).
- Rounds, analysis and the web pickers read the scheme (expose it at GET /v1/models: allowed and default models per role for the workspace's plan), so the UI never hard-codes model names.
- docs/api.md and plan.md 5a updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rounds and analyses choose models only through the scheme; per-tier defaults and allowed lists apply
- [x] #2 Validators can't be set to non-strong models outside local dev
- [x] #3 GET /v1/models returns the workspace's allowed and default models per role
- [x] #4 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Owner decisions (2026-12-05): validator gpt-4.1 on free and pro, a stronger one on premium (e.g. claude-opus-5-5), swappable. Caller gpt-4.1-mini on every plan; premium may pick any allowed caller; groq only in local dev. Defaults live in Go; an optional models.json (path from env) overrides them; change and restart the API. Order: hb-57, then hb-56, then hb-58.

Owner (2026-12-05): no caller/validator separation for now (same maker and even same model allowed); at release switch to 'never the same model'. Implemented as the scheme's separation setting (none | model | maker).

Restarted api and worker (make dev-restart). keys.Sources now always loads the allowance (it carries the plan); before, the plan was read only when platform keys existed. Premium has no token cap yet (PLAN_TOKEN_CAPS lists free and pro), so a premium workspace runs only on its own keys until a cap is set. Web follow-up: hb-61 (round form reads /v1/models).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
New apps/api/internal/models: the model scheme. Per plan (free, pro, premium; unknown plans use free), the caller, validator and analysis models, best first. Defaults: callers gpt-4.1-mini; validators gpt-4.1 (premium: claude-opus-5-5 first); analysis gpt-4.1-mini (premium gpt-4.1). Groq models are local only (ALLOW_PRIVATE_BOT_URLS=true). Separation setting none|model|maker, now none (owner: model at release). MODELS_FILE overrides it (validated at startup). Rounds (pickCaller, pickValidator) and analysis choose only through the scheme, with plain field errors; caller is now optional. GET /v1/models lists models per role with key and default flags. Docs: api.md Models, plan.md, .env.example. Verified: make check; models_test (defaults, separation, Load), TestRoundModelChoice, TestModelsEndpoint, TestGroqIsLocalOnly, analysis and usage tests; API restarted and the route answers.
<!-- SECTION:FINAL_SUMMARY:END -->
