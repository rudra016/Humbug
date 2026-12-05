---
id: HB-41
title: 'Bug: provider brand icons + settings nav icon-only'
status: In Progress
assignee:
  - '@cursor'
created_date: '2026-12-05T13:01:06Z'
updated_date: '2026-12-05T13:05:46Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 41000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Provider icons should use react-icons org marks (OpenAI, Anthropic, Gemini/Google). Dashboard nav Settings link should be icon-only (drop the Settings label).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ProviderIcon uses react-icons for anthropic, openai, gemini
- [x] #2 Dashboard nav Settings is icon-only with accessible name
- [x] #3 make check / lint+tsc pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
- [x] #4 Checks for the touched area pass (see AGENTS.md)
- [x] #5 Implementation notes say what changed and how it was verified
- [x] #6 Only this task files committed, message starts with task id
<!-- DOD:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
ProviderIcon uses SiAnthropic, RiOpenaiFill, SiGooglegemini via react-icons. Dashboard nav Settings is icon-only with aria-label. Verified: tsc + lint:web pass.
<!-- SECTION:FINAL_SUMMARY:END -->
