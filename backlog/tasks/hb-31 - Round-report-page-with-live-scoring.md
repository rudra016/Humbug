---
id: HB-31
title: Round report page with live scoring
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T12:07:37Z'
labels:
  - web
dependencies:
  - HB-28
priority: high
type: feature
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Report on the round page (or /rounds/{id}/report): one row per persona (face, name, understanding n/5, only did what was asked, same actions across runs, plain language), from GET .../rounds/{id}/report, then issues grouped by severity with run, turn and quote, each linking to that turn on the run page. While the round is scoring, personas fill in as score events arrive on the existing SSE stream (event: score, data: PersonaReport); show validator errors plainly. A Rescore button for owner/admin on done rounds. Contract: docs/api.md (Scores, Live round progress). Build against fixtures if hb-28 isn't Done; don't change the contract, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Persona table and issues by severity, linked to turns
- [ ] #2 Scores fill in live during scoring; Rescore works
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
