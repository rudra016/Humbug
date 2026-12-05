---
id: HB-17
title: Workspace provider keys, encrypted at rest
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
labels:
  - api
  - db
dependencies:
  - HB-16
priority: high
type: feature
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
BYO provider keys for the caller and validator models (plan.md: never resell tokens). Endpoints in docs/api.md (Provider keys). Envelope encryption: a random data key per secret (AES-256-GCM), wrapped with ENCRYPTION_KEY; store ciphertext, wrapped_dek, last4 (provider_keys table exists). Keys never leave the API in responses or logs. A decrypt helper for the worker.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GET/PUT/DELETE per docs/api.md; owner/admin only for changes; key never returned
- [ ] #2 Encryption round-trip and tamper tests; API refuses to store keys when ENCRYPTION_KEY is unset
- [ ] #3 DB-backed handler tests
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
