---
id: HB-49
title: 'Settings: plan, monthly allowance and usage'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T13:28:52Z'
labels:
  - web
dependencies: []
priority: medium
type: feature
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
hb-40 added platform keys by plan (docs/api.md, Plans and usage). Settings should show it, next to the provider keys:
- The plan name, and the platform-key allowance as used of cap this month (a simple meter, using the existing tokens).
- For each provider, which key it would use now, from GET /v1/usage sources: the workspace's own key, the platform's key, or none. When none and the allowance is used, say that adding your own key keeps it working.
- This month's usage by provider and key source (calls, tokens), compact.
- Follow plan.md 3a; reuse the provider icons from hb-34; no new colours.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Plan, allowance meter and per-provider key source render from GET /v1/usage
- [ ] #2 Usage this month shows by provider and key source
- [ ] #3 make check passes; page loads with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
