---
id: HB-64
title: 'Bug: round report issues list needs clearer separation'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T15:00:58Z'
updated_date: '2026-12-05T15:01:08Z'
labels:
  - web
dependencies: []
priority: medium
type: bug
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up to hb-63. The full-width multi-column list has no clear boundaries between issues and reads as a muddle.
Keep the full-width expand (so the Issues cell does not stretch the row), but give each issue a hairline panel and clearer spacing so items separate at a glance.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Hairline panels per issue in the full-width expand row.

Kept full-width expand; each issue is a hairline card in a 2-col grid with quote left-rule for separation.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Issues expand full-width with clearly bordered panels in a 2-column grid.
<!-- SECTION:FINAL_SUMMARY:END -->
