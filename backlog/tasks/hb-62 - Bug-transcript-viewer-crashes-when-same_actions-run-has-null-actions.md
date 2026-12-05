---
id: HB-62
title: 'Bug: transcript viewer crashes when same_actions run has null actions'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:57:11Z'
updated_date: '2026-12-05T14:57:21Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 62000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: open a round, click run R1/R2 (or a run that has same_actions scores).
Expected: transcript opens.
Actual: ReferenceError Cannot read properties of null (reading 'length') at transcript-viewer.tsx:180 — r.actions is null from the API.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Guarding null actions on same_actions runs in transcript-viewer.

Guarded r.actions null/empty in transcript-viewer; ScoreRunActions.actions typed as string[] | null. tsc+lint clean.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Transcript viewer no longer crashes when same_actions evidence has null actions per run. Verified with tsc and lint.
<!-- SECTION:FINAL_SUMMARY:END -->
