---
id: HB-9
title: 'humbug converse: play one persona against an HTTP bot'
status: To Do
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:11Z'
updated_date: '2026-12-05T11:30:18Z'
labels:
  - runner
dependencies:
  - HB-6
  - HB-7
  - HB-8
priority: medium
type: feature
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week 2 milestone from plan.md: a CLI command that runs one conversation locally with a persona brief, a caller model and an adapter, and prints the transcript.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 humbug converse --persona <file> --bot <config> plays a full conversation and prints the transcript
- [ ] #2 Provider keys read from the environment only
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Transcript contract shared with hb-11 (web): runs.transcript is an array of { role: "persona"|"bot", text, at: ISO time, latency_ms? (bot turns) }. --out JSON must use this shape.
<!-- SECTION:NOTES:END -->
