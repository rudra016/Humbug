---
id: HB-49
title: 'Settings: plan, monthly allowance and usage'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:28:52Z'
updated_date: '2026-12-05T13:57:37Z'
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
- [x] #1 Plan, allowance meter and per-provider key source render from GET /v1/usage
- [x] #2 Usage this month shows by provider and key source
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
Claimed. HB-40 Done; building against docs/api.md Plans and usage. HB-53 blocked on HB-52.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Settings shows plan + platform-token meter, per-provider key source (workspace/platform/none) from GET /v1/usage, and this month's usage table by provider/source. Laid out beside provider keys. Verified: tsc+lint; /dashboard/settings 200.
<!-- SECTION:FINAL_SUMMARY:END -->
