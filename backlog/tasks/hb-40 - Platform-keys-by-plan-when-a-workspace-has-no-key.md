---
id: HB-40
title: Platform keys by plan when a workspace has no key
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:15Z'
labels:
  - api
dependencies: []
priority: medium
type: feature
ordinal: 40000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per plan.md 5a: one key resolver used by caller, validator and analysis: workspace key, else a platform key (env) if the workspace's plan allows, with a per-plan usage cap recorded per call. Plans start as a simple column with a default free plan; billing comes later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rounds run without workspace keys within the plan cap
- [ ] #2 Usage recorded per workspace and provider
- [ ] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
