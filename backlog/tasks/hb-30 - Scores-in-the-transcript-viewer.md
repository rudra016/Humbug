---
id: HB-30
title: Scores in the transcript viewer
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T12:07:36Z'
updated_date: '2026-12-05T12:17:16Z'
labels:
  - web
dependencies:
  - HB-27
priority: high
type: feature
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On the run page: the run's scores from RunView (docs/api.md, Scores): understanding n/5, only did what was asked, plain language, and the persona's same actions, each with its one-line reason. Findings sit beside the turn they point at (evidence.findings[].turn is the transcript index) with the note and severity; only_asked shows the actions list; same_actions shows each run's actions side by side and links to the other runs. Runs that aren't scored yet show nothing, not placeholders. Update run-types.ts to the contract's Score shape and the fixtures. Plain words for labels (no validator ids in the UI). Contract is docs/api.md; build against fixtures if hb-27 isn't Done; don't change the contract, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules; the faces are the only illustration.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Run page shows the four scores with reasons, and findings next to their turns
- [x] #2 Unscored, failed and running runs render cleanly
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
Claimed by @cursor; building against docs/api.md Scores + fixtures until HB-27 lands.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Updated Score shape to docs/api.md (findings, actions, runs, model/prompt_version). Transcript viewer shows four plain-language scores with reasons; only_asked actions list; same_actions runs side-by-side with links; findings with severity beside turns. Unscored runs show no score UI. Fixtures refreshed. Verified: make check passes; /dev/transcript 200.
<!-- SECTION:FINAL_SUMMARY:END -->
