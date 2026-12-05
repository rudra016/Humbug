---
id: HB-33
title: 'Bug: back navigation from the round page bounces back to it'
status: To Do
assignee:
  - '@cursor'
created_date: '2026-12-05T12:53:35Z'
labels:
  - web
dependencies: []
priority: high
type: bug
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Steps: open a round (e.g. /dashboard/projects/support-bot/rounds/<id>, reached by starting a round from the project page), press the browser back button or the page's back link. Actual: you land on the round page again and can't get back to the project. Expected: back returns to the project page. Likely the start-round server action's redirect leaving a history entry that redirects again, or a router.replace/push in the live view; trace it and fix it. Also replace the text arrow on the back link with a back icon (from the icon set added in the UI polish task; if that isn't in yet, add lucide-react here).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Browser back and the back link both return to the project page from a round and a run page
- [ ] #2 Back link uses an icon, not a text arrow
- [ ] #3 make check passes; pages render with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->
