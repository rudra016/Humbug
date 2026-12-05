---
id: HB-52
title: 'Provider keys: accept and check a Groq key'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T13:56:37Z'
labels:
  - api
dependencies: []
priority: medium
type: feature
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
So a Groq (console.groq.com) key can be added from settings (hb-53). Today /v1/provider-keys accepts only anthropic, openai and gemini.
- Accept provider groq in PUT/DELETE/GET /v1/provider-keys, stored encrypted like the others. List it apart (an "other" group) so it is not offered as a caller or validator family yet.
- New POST /v1/provider-keys/{provider}/check (owner/admin): makes one cheap call with the stored key (Groq: GET https://api.groq.com/openai/v1/models) and returns {ok, error?, models?}. Works for every provider.
- docs/api.md updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A groq key can be saved, listed (last4) and deleted, and is never offered as a model family
- [ ] #2 The check endpoint reports a working key, a bad key and a network error plainly
- [ ] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
