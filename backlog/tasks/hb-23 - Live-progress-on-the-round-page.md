---
id: HB-23
title: Live progress on the round page
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T11:50:02Z'
labels:
  - web
dependencies:
  - HB-19
priority: medium
type: feature
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stream GET .../rounds/{id}/events on the round page (fetch with the Clerk token and a stream reader; EventSource can't send the header). Update counts, run statuses and turn counts as events arrive, and append turns live when a run's transcript is open. Reconnect on drop (refetch, then stream). Stop when 'end' arrives. Motion stays minimal per plan.md 3a item 8. Shapes are in docs/api.md (the contract; read it first). If the API task isn't Done yet, build against fixtures in the exact shape and switch to the API when it lands; don't change the contract on your side, ask @claude. Follow plan.md 3a, including the 2026-12-05 rules (no eyebrows, mono only for literal values, spacing over dividers). Server components call the API with apiGet/apiPost; writes go through server actions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Round page updates live without refresh while a round runs
- [ ] #2 An open run transcript grows turn by turn
- [ ] #3 Reconnects after a dropped stream; stops at end
- [ ] #4 make check passes; no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
