---
id: HB-10
title: 'Bug: make dev-restart s=worker exits with status 1'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:21:14Z'
updated_date: '2026-12-05T11:21:19Z'
labels:
  - infra
dependencies: []
priority: medium
type: bug
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found during hb-6. scripts/dev.sh restart ended with '[[ $2 == api ]] && {...}', which evaluates false for worker and web, so the script (set -e) exited 1 although the restart worked. Make printed 'Error 1'.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 make dev-restart s=worker and s=web exit 0 after a successful restart
- [x] #2 make dev-restart s=api exits non-zero only when the API fails its health check
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Replaced the trailing '&&' test with an if block; api restart exits 1 only when /healthz stays down. Verified: restart worker and web exit 0, api restart reports healthy.
<!-- SECTION:FINAL_SUMMARY:END -->
