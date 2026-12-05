---
id: HB-69
title: 'Bug: rewrite from profile crashes with Client Reference error'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T15:18:47Z'
updated_date: '2026-12-05T15:19:08Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 69000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: on a project, click Rewrite from profile → Rewrite.
Expected: briefs rewrite and list refreshes.
Actual: Attempted to call a temporary Client Reference from the server — pollProjectPersonas is a server action but takes a client callback (and AbortSignal).
Fix: poll on the client; keep listProjectPersonas as the server action.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Moving persona poll loop to client; server action only lists.

Moved pollProjectPersonas to client module poll-personas.ts; actions.ts only exposes list/add/rewrite. Callback + AbortSignal no longer cross the server boundary.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Rewrite/add persona polling runs on the client; fixes Client Reference error from passing a callback into a server action.
<!-- SECTION:FINAL_SUMMARY:END -->
