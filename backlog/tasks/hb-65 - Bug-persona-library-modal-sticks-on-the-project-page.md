---
id: HB-65
title: 'Bug: persona library modal sticks on the project page'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T15:04:34Z'
updated_date: '2026-12-05T15:05:04Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 65000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: open Browse library on a project (or add presets).
Expected: modal opens/closes cleanly.
Actual: modal content/backdrop stays stuck. Causes: (1) Tailwind flex on dialog overrides closed display:none; (2) onAdded remounts PersonasSection while dialog still open, orphaning the backdrop.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. Fix dialog display + close before remount; allow cancel during poll.

Fixed: dialog uses open:flex (not bare flex) so closed stays display:none; close+abort before onAdded remount; Cancel always available; poll accepts AbortSignal.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Persona library modal no longer sticks: closed dialog stays hidden, backdrop cleared before remount, cancel aborts poll.
<!-- SECTION:FINAL_SUMMARY:END -->
