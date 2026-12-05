---
id: HB-38
title: 'Project analysis agent: probe the bot and write a project profile'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:14Z'
labels:
  - api
  - worker
  - db
dependencies: []
priority: high
type: feature
ordinal: 38000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per plan.md 5a. On project create (and on demand), a job runs an agentic analysis: a few safe probe messages to the bot through packages/core/bot, plus any supplied system prompt/docs, with tool-using LLM calls to decide the next probe, ending in a structured profile (purpose, users, actions it can take, facts and limits, tone, jargon, risks). Store it versioned on the project; expose status and profile in the API (docs/api.md first) so the web can show progress (20-30 s). Uses the workspace key, else the platform key if the plan allows (single resolver).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Profile generated against the demo bot and a live bot; stored and versioned
- [ ] #2 API exposes analysis status and profile; docs updated
- [ ] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
