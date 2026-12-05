---
id: HB-8
title: 'Bot adapters: HTTP template and chat-completions'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:11Z'
updated_date: '2026-12-05T11:17:30Z'
labels:
  - api
dependencies:
  - HB-6
priority: medium
type: feature
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Adapters that send one persona turn to the target bot and return its reply (plan.md section 4, Bot adapters 1 and 2). Lives in the shared Go module from hb-6.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 HTTP adapter: request template with {{message}} and {{history}}, headers, and a response path to extract the reply
- [ ] #2 Chat-completions adapter for OpenAI-compatible endpoints
- [ ] #3 Connection test function used by the project settings page
- [ ] #4 Tests with httptest servers
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
