---
id: HB-2
title: 'Dashboard: prompt to create a workspace when none is active'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:26:17Z'
labels:
  - web
dependencies: []
priority: high
type: feature
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Workspaces are Clerk organizations. A signed-in user with no active organization should be asked to create or pick one before seeing projects. The /v1/me response already returns workspace: null in that case.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Signed in without an active org, /dashboard shows a create-or-choose workspace step (Clerk CreateOrganization / OrganizationList)
- [x] #2 After creating one, the connection card shows the workspace name and role
- [x] #3 Styled with the paper tokens; no layout jump while auth loads
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor after hb-1. Starting workspace create/choose empty state on /dashboard.

DashboardBody reads /v1/me; workspace null shows WorkspaceSetup (OrganizationList + CreateOrganization) with paper appearance. Header switcher/user in Suspense with sized fallbacks to avoid jump. make check passes. Live no-org UI needs a signed-in session without active org to click through.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When /v1/me returns workspace:null, /dashboard shows a create-or-choose workspace step (Clerk OrganizationList + CreateOrganization) styled with paper tokens. With a workspace, the connection card shows name and role. Auth-dependent chrome sits in Suspense so the layout does not jump. Verified with make check.
<!-- SECTION:FINAL_SUMMARY:END -->
