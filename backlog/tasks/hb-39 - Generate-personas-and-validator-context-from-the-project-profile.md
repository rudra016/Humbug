---
id: HB-39
title: Generate personas and validator context from the project profile
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:15Z'
labels:
  - api
  - worker
dependencies:
  - HB-38
priority: high
type: feature
ordinal: 39000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per plan.md 5a and section 6. From the profile, pick archetypes and write domain-specific briefs, expected behaviour and unknown terms (replacing the fixed starter set for new projects). Pass the profile to the validators as project context (actions that count, known limits, jargon, expectations), bumping prompt versions. Golden set stays as an internal regression check only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 New project gets profile-based personas
- [ ] #2 Validators receive project context; golden set still passes
- [ ] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
