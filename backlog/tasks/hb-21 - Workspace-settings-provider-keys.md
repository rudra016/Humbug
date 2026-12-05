---
id: HB-21
title: 'Workspace settings: provider keys'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:50:01Z'
labels:
  - web
dependencies:
  - HB-17
priority: high
type: feature
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A settings page (linked from the dashboard header) where owners/admins add, replace and remove the workspace's Anthropic, OpenAI and Gemini keys via /v1/provider-keys. Show provider, last 4 characters and date only; the key field is a password input that clears after saving and is never echoed back. Members and viewers see which providers are set, without controls. One line of copy: keys are encrypted and only used to run your rounds. Shapes are in docs/api.md (the contract; read it first). If the API task isn't Done yet, build against fixtures in the exact shape and switch to the API when it lands; don't change the contract on your side, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers). Server components call the API with apiGet/apiPost; writes go through server actions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owner/admin can add, replace and remove keys; others see read-only status
- [ ] #2 The key is never displayed after saving; last4 and date shown
- [ ] #3 make check passes; page renders with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
