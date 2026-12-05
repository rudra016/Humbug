---
id: HB-66
title: 'Bug: an analysis whose job was discarded stays queued and blocks new ones'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T15:04:48Z'
labels:
  - api
dependencies: []
priority: low
type: bug
ordinal: 66000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Split from hb-51. If an analyze job is discarded or cancelled before the worker marks the analysis (e.g. a worker without that job kind, as in hb-51), the analysis row stays queued forever and POST /analyze answers 409 'an analysis is already running'. Expected: the active check ignores analyses whose River job is finished (discarded/cancelled/completed), or marks them failed. hb-51 removed the usual cause (stray workers), so this is rare now.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
