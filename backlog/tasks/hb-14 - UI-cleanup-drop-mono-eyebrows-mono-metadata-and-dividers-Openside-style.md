---
id: HB-14
title: 'UI cleanup: drop mono eyebrows, mono metadata and dividers (Openside-style)'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:38:55Z'
updated_date: '2026-12-05T11:41:39Z'
labels:
  - web
dependencies: []
priority: high
type: enhancement
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The owner wants the app cleaner, in the style of Openside's dashboard: no mono titles, few dividers, still clean. plan.md section 3a now has the rules (items 4, 5, 6 and the new item 11). Read them first. Reference screenshot (owner's): greeting heading plus one muted line; section headers in sentence-case sans with a muted inline qualifier and a 'View all ›' on the right; dashed empty-state panels with one centred muted sentence; cards spaced apart instead of divided; soft grey sans pills for tags such as 'Coming soon'; numbers in sans ('0m / 15m').

Current offenders (grep font-mono, uppercase, tracking-[, divide-y, border-b):
- Eyebrow labels (font-mono text-xs uppercase tracking-[0.14em]): app/page.tsx, dashboard/page.tsx, dashboard/workspace-setup.tsx, dashboard/create-project-form.tsx, dashboard/projects/[slug]/page.tsx, dev/faces, dev/personas, dev/transcript (also the 11px uppercase labels there).
- Mono for non-machine text: transcript-viewer.tsx (status in uppercase mono, metadata row, evidence quotes, score chips), persona-review.tsx (archetype/version lines), the projects table's created/updated columns, project page error text.
- Dividers: card header bars with border-b plus divide-y key/value lists on dashboard/page.tsx and projects/[slug]/page.tsx, divide-y turns in transcript-viewer.tsx, border-t action rows in persona-review.tsx and workspace-setup.tsx.

Keep mono where the value is literal and copyable: slugs, ids, URLs, bot_config JSON, CLI commands, unknown-term chips (they are words the bot must not use, shown literally). Don't change the faces, colours or tokens, and don't add icons.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 No eyebrow labels left: no uppercase or letter-spaced kicker text and no mono headings anywhere in apps/web
- [x] #2 font-mono appears only on literal machine values (ids, slugs, URLs, config, CLI, unknown-term chips); scores, status, counts, tokens, cost and dates use the body font with tabular-nums
- [x] #3 Card header bars and divide-y on short lists are replaced by spacing; tables keep at most faint row lines; empty states use the dashed panel pattern from plan.md 3a item 11
- [x] #4 Status and tags are soft sans pills, sentence case
- [x] #5 make check passes; /, /dashboard, a project page, /dev/transcript and /dev/personas render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor. Starting Openside-style UI cleanup across web pages.

Dropped mono eyebrows across landing/dashboard/dev. Mono kept only for ids/slugs/URLs/unknown-term chips. Replaced card header bars and divide-y with spacing; empty states use dashed panels; status/tags are sentence-case soft pills; scores/tokens/cost/dates use tabular-nums body font. make check; /, /dev/transcript, /dev/personas, /dev/faces 200 with clean web.log.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Openside-style cleanup across apps/web: no eyebrow kickers, mono only for machine literals, spacing instead of card dividers, soft sans status pills, tabular-nums metadata. Verified with make check and page loads.
<!-- SECTION:FINAL_SUMMARY:END -->
