---
id: HB-29
title: Validator model on the New round form
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T12:07:36Z'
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
- [ ] #1 Validator picker with the different-family rule and the one-key message
- [ ] #2 Round page shows the validator model
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
