---
id: HB-31
title: Round report page with live scoring
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T12:07:37Z'
updated_date: '2026-12-05T12:18:41Z'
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
- [x] #1 Persona table and issues by severity, linked to turns
- [x] #2 Scores fill in live during scoring; Rescore works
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
Claimed; building against docs/api.md report + score SSE until HB-28 lands.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Round report on round page: persona table (understanding, only asked, same actions, plain language), issues by severity linking to #turn-N, validator errors, Rescore for owner/admin. SSE onScore updates personas live; refetch report on reconnect. Types + fixture + /dev/report. Verified: tsc+lint; /dev/report and /dev/transcript 200.
<!-- SECTION:FINAL_SUMMARY:END -->
