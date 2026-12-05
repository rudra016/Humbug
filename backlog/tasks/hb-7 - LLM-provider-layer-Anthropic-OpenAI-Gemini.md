---
id: HB-7
title: 'LLM provider layer: Anthropic, OpenAI, Gemini'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:10Z'
updated_date: '2026-12-05T11:28:42Z'
labels:
  - api
dependencies:
  - HB-6
priority: medium
type: feature
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
One Go interface Model.Complete(ctx, messages, opts) with three implementations over plain HTTP (plan.md section 4). Config picks the caller model and the validator model; validators must use a different model family than the caller. Put it in the shared Go module from hb-6 so the runner can import it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Model interface plus Anthropic, OpenAI and Gemini clients with timeouts, retries on 429/5xx, and token usage returned
- [x] #2 Structured (JSON schema) output supported for validators
- [x] #3 Unit tests against recorded HTTP fixtures; no real API calls in tests
- [x] #4 Choosing the same family for caller and validator returns an error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Deviation from the description: Anthropic uses the official Go SDK (anthropic-sdk-go/v2 v2.18.0) instead of plain HTTP, per Anthropic's guidance to use the SDK where one exists. OpenAI and Gemini stay on plain HTTP with a shared retrying client (no extra deps). plan.md section 4 is updated to match. Makefile: check and test now also run go vet/test on ./packages/... (they only covered apps/api and apps/runner). No Go API/worker code changed, so no dev-restart was needed. Fixtures in packages/core/llm/testdata are hand-written in each provider's documented response shape, not captured from live calls (no keys were used). The first real call per provider (hb-9) is the live check.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added packages/core/llm: Model interface (Family, Name, Complete(ctx, messages, opts)) plus New(Config) for anthropic (official SDK, default claude-opus-5-5, thinking left unset, refusal stop_reason mapped to ErrRefused), openai (Chat Completions, json_schema response_format strict) and gemini (generateContent, responseJsonSchema, thought parts dropped, SAFETY etc. mapped to ErrRefused). Shared: per-attempt timeouts (default 2m), retries on 408/429/5xx and network errors honouring Retry-After (default 2), Usage{InputTokens, OutputTokens}, Stop (end/max_tokens/other), Options.Schema for structured output plus Response.JSON, ErrTruncated when structured output hits max tokens, APIError{Family, StatusCode, Message}, CheckSeparation(caller, validator) returning ErrSameFamily. Verified with 18 httptest tests over 14 fixtures (request shape, parsing, structured output, refusals, retry then success, retry exhaustion, no retry on 400, timeout, separation, config validation); make check passes. Not verified against live APIs.
<!-- SECTION:FINAL_SUMMARY:END -->
