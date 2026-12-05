---
id: HB-5
title: Restyle Clerk sign-in, sign-up and switcher to the paper look
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:15:00Z'
updated_date: '2026-12-05T11:28:12Z'
labels:
  - web
dependencies: []
priority: low
type: enhancement
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Clerk's ready-made components look generic. Theme them with Clerk appearance options so they match plan.md 3a: paper background, ink text, burnt-orange primary, 6px radius, Hanken Grotesk / Bricolage Grotesque.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sign-in, sign-up, UserButton and OrganizationSwitcher use our colours, fonts and radii
- [x] #2 Sign-in page shows the Humbug wordmark above the form
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor. Extending paperAppearance for SignIn/SignUp/OrganizationSwitcher.

Global ClerkProvider appearance=paperAppearance (paper/ink/accent, 6px radius, Hanken/Bricolage). Sign-in and sign-up show Humbug wordmark above the form. Verified /sign-in visually (wordmark + orange primary) and make check.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Themed Clerk via paperAppearance on ClerkProvider (colours, fonts, radii). Sign-in and sign-up pages show the Humbug wordmark above the form. Verified on /sign-in and with make check.
<!-- SECTION:FINAL_SUMMARY:END -->
