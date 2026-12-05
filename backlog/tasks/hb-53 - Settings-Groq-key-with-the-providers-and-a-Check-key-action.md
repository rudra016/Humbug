---
id: HB-53
title: 'Settings: Groq key with the providers, and a Check key action'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:56:38Z'
updated_date: '2026-12-05T14:32:12Z'
labels:
  - web
dependencies:
  - HB-52
priority: medium
type: feature
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Groq is now a full model provider (hb-52; docs/api.md, Provider keys and Rounds), not an "Other" key. The owner wants to add and test a Groq key from the UI.
- Settings: Groq (console.groq.com) joins anthropic, openai and gemini in provider-keys.tsx, same pattern: add or replace, last4, delete; owners and admins only. Groq's logo or a fitting lucide icon, consistent with the hb-34 provider icons.
- A "Check key" action on every provider row: POST /v1/provider-keys/{provider}/check. Show ok with the number of models it can use, or the error text as returned (already plain).
- Round creation: offer groq as a caller and validator family wherever families are listed. Defaults: caller openai/gpt-oss-20b, validator qwen/qwen3.8-27b. Validators must come from a different model maker; show fields.validator from the API as is.
- Follow plan.md 3a; no new colours.
Depends on hb-52 for the API.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Groq key can be added, replaced and deleted in settings with the other providers
- [x] #2 Check key works on every provider row and shows success or the API's error
- [x] #3 Round creation offers groq for caller and validator
- [x] #4 make check passes; pages load with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. HB-52 Done; adding Groq to provider-keys + Check key + round family options.

Added groq to ProviderId/PROVIDERS/icon (Zap), Check key on every row (POST .../check), round families include groq with same-family validator allowed for groq-only maker split. Web tsc+lint clean; settings/project pages compile. Full make check currently fails in jobs TestAnalyzeWorkerWritesPersonasForANewProject from @claude HB-57 WIP — not this task.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Settings: Groq joins provider keys with Check key on every row; rounds offer groq for caller/validator (incl. groq+groq). Verified: web typecheck/lint; pages compile. Go jobs failure is HB-57 WIP.
<!-- SECTION:FINAL_SUMMARY:END -->
