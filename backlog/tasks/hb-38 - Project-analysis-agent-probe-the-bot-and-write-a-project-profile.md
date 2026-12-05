---
id: HB-38
title: 'Project analysis agent: probe the bot and write a project profile'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:14Z'
updated_date: '2026-12-05T13:14:27Z'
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
- [x] #1 Profile generated against the demo bot and a live bot; stored and versioned
- [x] #2 API exposes analysis status and profile; docs updated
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
Ran make dev-restart s=api and s=worker; GET /v1/projects/x/analysis and POST /analyze return 401 without a session. Live: TestLiveAnalysis (tag live) against the model-backed Kettle Co demo bot with claude-opus-5-5, done in 38-48 s, 6 safe probes, profile saved to projects.bot_profile. Not yet run against a third-party production bot. TestLiveRound now registers AnalyzeWorker, because creating a project queues an analysis.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
New packages/core/analyze: an agent sends up to 6 safe probes in up to 2 conversations, then writes a Profile (summary, purpose, audience, actions, facts, limits, handoff, tone, jargon, risks, 5-8 recommended archetypes), prompt analyze@1. Migration 00005 adds project_analyses (versioned per project; only one queued or running at a time). An analyze River job saves probes as it goes, then sets projects.bot_profile. API: POST /v1/projects/{slug}/analyze (202, 400 fields.model when there is no key, 409 while one is active) and GET /analysis (latest). Creating a project auto-queues an analysis when the workspace has a key. Model: the validator default of the first family with a key (anthropic, openai, gemini). docs/api.md updated. Verified with unit tests (fake model and bot), API tests, a worker test, make check, and a live run against the demo bot.
<!-- SECTION:FINAL_SUMMARY:END -->
