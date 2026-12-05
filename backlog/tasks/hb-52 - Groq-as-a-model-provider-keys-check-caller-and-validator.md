---
id: HB-52
title: 'Groq as a model provider: keys, check, caller and validator'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T13:56:37Z'
updated_date: '2026-12-05T14:28:38Z'
labels:
  - api
  - worker
dependencies: []
priority: medium
type: feature
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner asked (2026-12-05) for Groq as a full model family, not just a stored key.
- packages/core/llm: family groq through Groq's OpenAI-compatible API (https://api.groq.com/openai/v1).
- Caller/validator separation goes by the model's maker, not the host: groq's openai/gpt-oss-* count as openai.
- Defaults for groq as caller and validator, chosen from models the key can use and checked against the golden set.
- API: groq in /v1/provider-keys, rounds, validator and analysis picks, platform keys (PLATFORM_GROQ_API_KEY) and usage; LLM_CONCURRENCY default.
- New POST /v1/provider-keys/{provider}/check: one cheap call with the stored key, returns {ok, error?, models?}.
- docs/api.md and .env.example updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Groq works as caller and as validator in a round; separation counts the model's maker
- [x] #2 Groq keys can be saved, listed, deleted and checked; check reports working, bad key and network errors plainly
- [x] #3 Golden set result recorded for the groq validator default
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
Owner (2026-12-05): validators stay on strong models (OpenAI); Groq is for local testing and the demo bot. Stopped the Qwen golden rerun. Before closing: Groq stays a caller family but is never picked automatically as a validator; the full policy is hb-56.

Golden set: openai/gpt-oss-120b on Groq 60/61 (Opus 61/61). The qwen/qwen3.8-27b rerun was stopped at the owner's call (validators stay on strong models); its earlier 49/61 was disturbed by a parallel run and timeouts, so it isn't a fair score. Groq is now manualOnly: never picked automatically as a validator or for analysis, only when asked for by name. Restarted api and worker (make dev-restart).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Groq is a fourth provider: keys (migration 00007), POST /provider-keys/{provider}/check (lists models with the stored key; plain errors for bad key, quota, network), caller default openai/gpt-oss-20b, and validator when asked for by name. Separation is by model maker (llm.Maker, llm.CheckSeparation). Groq is never picked automatically as a validator or analysis model. Retries honour Groq's 'try again in' hint and json_validate_failed; concurrency 1 by default. Verified: make check, groq_test.go (keys, check, maker-based picking), live CLI caller run, golden gpt-oss-120b 60/61, check route live on :8080.
<!-- SECTION:FINAL_SUMMARY:END -->
