---
id: HB-61
title: 'Round form: pick models from GET /v1/models'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:40:10Z'
updated_date: '2026-12-05T14:44:24Z'
labels:
  - web
dependencies:
  - HB-56
priority: high
type: bug
ordinal: 61000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Since hb-56, models come from the plan's model scheme and caller/validator separation is 'none' for now (owner, 2026-12-05). The round form (apps/web/src/app/dashboard/projects/[slug]/rounds-section.tsx) still filters out validators from the caller's family (except groq). So a workspace with only an OpenAI key can't pick a validator, although the API now accepts openai gpt-4.1 judging gpt-4.1-mini. It also hard-codes groq model placeholders.
Expected: read GET /v1/models (docs/api.md, Models) and offer the plan's caller and validator models as choices (family and model), preselect the 'default' ones, show the ones without a key as unavailable, and drop the client-side family filter (the API reports separation problems in fields.validator). The free-text model fields go away. The analysis model shown on the project page comes from the analysis record as today.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Wiring round form to GET /v1/models; drop family filter and free-text model fields.

Round form now loads GET /v1/models: caller/validator selects with family+model, defaults preselected, no-key options disabled, free-text model fields and family filter removed. API fields.validator shown as-is. Verified make check; project page compiles.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Round form picks caller/validator from GET /v1/models (plan scheme). Dropped family filter and free-text models. Verified with make check.
<!-- SECTION:FINAL_SUMMARY:END -->
