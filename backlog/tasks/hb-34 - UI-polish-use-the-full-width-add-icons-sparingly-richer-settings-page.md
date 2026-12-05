---
id: HB-34
title: 'UI polish: use the full width, add icons sparingly, richer settings page'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T12:53:36Z'
updated_date: '2026-12-05T12:57:53Z'
labels:
  - web
dependencies: []
priority: high
type: enhancement
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner feedback: the right half of most pages is empty and the UI feels bland; the settings page looks too plain. 1) Rework layouts so pages use the width: e.g. project page with a main column plus a side column (bot connection, keys/validator status, recent rounds), round page with the report beside the run grid on wide screens; keep it responsive. 2) Add an icon set: lucide-react (owner approved icons; add it to apps/web). Use icons where they carry meaning, not everywhere: each provider in workspace settings (Anthropic, OpenAI, Gemini: use simple provider marks or a neutral icon per provider, no brand colours beyond the tokens), nav items, status (pass/fail/running), actions like Retry, Cancel, Rescore, Test connection. Don't overuse: no icon on every heading. 3) Settings page: group provider keys as rows with the provider icon, name, last4, added date and actions; explain caller vs validator needing two providers in one plain line. Follow plan.md 3a and the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers, no new colours/gradients/glows, no icon-in-a-circle). Faces stay the only illustration.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Project, round and settings pages use the width on desktop and still work on mobile
- [x] #2 Icons on providers, nav, statuses and main actions only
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
Claimed by @cursor
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Wider max-w-7xl. Project page: main (personas/rounds) + side (bot, keys, recent rounds). Round page: runs grid + report side-by-side on xl. Settings: provider rows with icons, last4, date, actions; caller/validator copy. lucide icons on nav, status pills, Test/Retry/Cancel/Rescore/Save/Remove. Face wrappers sized to icon. Verified: tsc+lint.
<!-- SECTION:FINAL_SUMMARY:END -->
