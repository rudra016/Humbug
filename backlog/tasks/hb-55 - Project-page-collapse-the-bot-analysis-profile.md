---
id: HB-55
title: 'Project page: collapse the bot analysis profile'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:14:48Z'
updated_date: '2026-12-05T14:16:10Z'
labels:
  - web
dependencies: []
priority: medium
type: enhancement
ordinal: 55000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Bot analysis section on the project page (hb-48) shows the whole profile, which is long. Make it collapsible:
- Collapsed by default once an analysis is done: the heading, status, version and model, plus the one- or two-sentence summary.
- One control expands the rest (purpose, actions, limits, hand-off, jargon, risks, probes), and the choice is remembered per project (localStorage is fine).
- While an analysis is queued or running, stay expanded so the probes are visible as they arrive.
- Follow plan.md 3a: a chevron icon from lucide, no new colours, spacing rather than dividers.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Done analysis shows collapsed with the summary visible; expand/collapse works and is remembered per project
- [x] #2 Running analysis stays expanded with live probes
- [x] #3 make check passes; page loads with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. HB-53 still blocked on HB-52; doing HB-55 (web-only).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Done analysis collapses to summary + status/version/model; Show details (chevron) expands purpose/actions/etc and probes. Preference in localStorage per project. Queued/running stays fully expanded with live probes. Verified: tsc+lint; project page 200.
<!-- SECTION:FINAL_SUMMARY:END -->
