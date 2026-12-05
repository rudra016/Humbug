---
id: HB-63
title: 'Bug: round report issues expand as a tall stack in one table cell'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:59:36Z'
updated_date: '2026-12-05T14:59:52Z'
labels:
  - web
dependencies: []
priority: medium
type: bug
ordinal: 63000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: open a round report, click the Issues count on a persona with several findings.
Expected: issues readable without leaving a tall empty table body.
Actual: details opens a vertical stack of issue cards inside the Issues column; other columns stay empty and the table looks sparse.
Fix: full-width row under the persona (colspan) with a compact multi-column list, not cards in one cell.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Moving issues into a full-width expandable row with a compact list.

Issues open as a full-width row under the persona (colspan 7) with a 2–3 column compact list, no stacked cards in the Issues cell. tsc+lint clean.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Round report issues expand into a full-width compact multi-column list under the persona row instead of stacking cards in one cell.
<!-- SECTION:FINAL_SUMMARY:END -->
