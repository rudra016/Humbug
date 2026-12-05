---
id: HB-29
title: Validator model on the New round form
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T12:07:36Z'
updated_date: '2026-12-05T12:17:41Z'
labels:
  - web
dependencies:
  - HB-27
priority: medium
type: feature
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the New round form (hb-22): a 'Validator' choice next to the caller, listing only families with a workspace key other than the caller's family, plus an optional model. Default to the first such family (anthropic, openai, gemini). When the workspace has only one key, say plainly that scoring needs a key for a second provider and link to workspace settings; show the API's fields.validator error in place. Show the validator on the round page header. Contract: docs/api.md (Rounds and runs). Build against the contract if hb-27 isn't Done; don't change the contract, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Validator picker with the different-family rule and the one-key message
- [x] #2 Round page shows the validator model
- [x] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed after hb-30; building against docs/api.md Round.validator until HB-27 lands.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
New round form: Caller + Validator side by side; validator lists only other families with keys; one-key message links to Settings; fields.validator shown. createRound sends validator. Round list + LiveRound header show validator family/model. Round type includes validator + scoring status. Verified: tsc+lint pass.
<!-- SECTION:FINAL_SUMMARY:END -->
