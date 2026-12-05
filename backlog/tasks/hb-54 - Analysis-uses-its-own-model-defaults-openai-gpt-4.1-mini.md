---
id: HB-54
title: 'Analysis uses its own model defaults (openai: gpt-4.1-mini)'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T14:14:48Z'
updated_date: '2026-12-05T14:41:20Z'
labels:
  - api
dependencies:
  - HB-56
priority: medium
type: bug
ordinal: 54000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: on support-bot (openai and gemini keys), press Re-analyze. Expected: the analysis runs on gpt-4.1-mini (owner's choice, 2026-12-05). Actual: v2 ran on gpt-4.1, because queueAnalysis uses the family's validator model.
Fix: a separate analysis model per family (openai gpt-4.1-mini; the others unchanged unless measured), and an optional {model: {family, model?}} body on POST /v1/projects/{slug}/analyze so a person can choose. Update docs/api.md (Project analysis).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Analyses default to the per-family analysis model; openai is gpt-4.1-mini
- [x] #2 POST /analyze accepts an optional model; bad family or no key gives 400 fields.model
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
Owner (2026-12-05): fold into the model scheme (hb-56); close when hb-56 sets openai gpt-4.1-mini as the analysis default.

Done in hb-56: the analysis default is the scheme's, openai gpt-4.1-mini (gpt-4.1 on premium); covered by TestAnalysisEndpoints.

AC 2 done here: POST /analyze takes an optional {model: {family, model?}} from the plan's analysis models; 400 fields.model otherwise (TestAnalysisModelChoice). Restarted api.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Analyses take the plan's analysis model from the hb-56 scheme (openai gpt-4.1-mini by default; gpt-4.1 on premium). POST /analyze accepts an optional model from the plan's list; not offered or no key gives 400 fields.model. Verified: make check, TestAnalysisEndpoints, TestAnalysisModelChoice.
<!-- SECTION:FINAL_SUMMARY:END -->
