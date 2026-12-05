---
id: HB-17
title: Workspace provider keys, encrypted at rest
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:49:44Z'
updated_date: '2026-12-05T11:53:47Z'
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
- [x] #1 GET/PUT/DELETE per docs/api.md; owner/admin only for changes; key never returned
- [x] #2 Encryption round-trip and tamper tests; API refuses to store keys when ENCRYPTION_KEY is unset
- [x] #3 DB-backed handler tests
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Envelope encryption in apps/api/internal/secrets: per-secret random 32-byte DEK (AES-256-GCM, random nonce), DEK wrapped with ENCRYPTION_KEY; AAD binds both to workspace+provider so rows can't be swapped. LoadProviderKey is the worker's helper. Keys are trimmed, 8-512 chars, no whitespace; only last4 is ever returned. Ran make dev-restart s=api; route answers 401 without a token.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
GET/PUT/DELETE /v1/provider-keys[/{provider}] per docs/api.md: owner/admin for changes, any role lists provider+last4+created_at, the key is never returned, 503 when ENCRYPTION_KEY is unset. secrets.Seal/Open (envelope AES-256-GCM with row-bound AAD) and secrets.LoadProviderKey for the worker. Verified: crypto tests (round trip, fresh ciphertexts, wrong master, tampered secret or DEK, other workspace/provider AAD, truncation, no master) and a DB-backed handler test (put trims and returns last4 only, ciphertext has no plaintext, worker helper decrypts, replace keeps one row, workspace isolation, member 403, unknown provider 404, bad keys 400, delete 204/404, 503 without master key). make check passes.
<!-- SECTION:FINAL_SUMMARY:END -->
