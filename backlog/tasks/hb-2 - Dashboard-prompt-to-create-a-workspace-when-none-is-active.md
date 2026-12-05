---
id: HB-2
title: 'Dashboard: prompt to create a workspace when none is active'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:14:59Z'
updated_date: '2026-12-05T11:17:28Z'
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
- [ ] #1 Signed in without an active org, /dashboard shows a create-or-choose workspace step (Clerk CreateOrganization / OrganizationList)
- [ ] #2 After creating one, the connection card shows the workspace name and role
- [ ] #3 Styled with the paper tokens; no layout jump while auth loads
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
