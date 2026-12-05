---
id: HB-53
title: 'Settings: Other section with a Groq key'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T13:56:38Z'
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
Add an "Other" section to settings, below the model providers, for keys that aren't caller or validator models yet. First entry: Groq (console.groq.com), used by the local demo bot.
- Same pattern as the existing provider keys (provider-keys.tsx): add or replace a key, show last4, delete. Owners and admins only.
- A "Check key" action calling POST /v1/provider-keys/groq/check (hb-52), showing whether it works and, if so, how many models it can use; on failure, the error in plain words.
- One short line saying what Groq is used for here (the local test bot). Groq's logo or a fitting lucide icon, consistent with the provider icons from hb-34; follow plan.md 3a, no new colours.
Depends on hb-52 for the API.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Other section with a Groq key: add, replace, delete, last4 shown
- [ ] #2 Check key shows success or a plain error
- [ ] #3 make check passes; page loads with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
