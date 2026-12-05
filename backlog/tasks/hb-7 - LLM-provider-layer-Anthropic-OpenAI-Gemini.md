---
id: HB-7
title: 'LLM provider layer: Anthropic, OpenAI, Gemini'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:10Z'
updated_date: '2026-12-05T11:17:30Z'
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
- [ ] #1 Model interface plus Anthropic, OpenAI and Gemini clients with timeouts, retries on 429/5xx, and token usage returned
- [ ] #2 Structured (JSON schema) output supported for validators
- [ ] #3 Unit tests against recorded HTTP fixtures; no real API calls in tests
- [ ] #4 Choosing the same family for caller and validator returns an error
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
