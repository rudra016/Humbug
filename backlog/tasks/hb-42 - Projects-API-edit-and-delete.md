---
id: HB-42
title: 'Projects API: edit and delete'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T13:05:44Z'
updated_date: '2026-12-05T13:07:15Z'
labels:
  - api
  - db
dependencies: []
priority: high
type: feature
ordinal: 42000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per docs/api.md (Projects): PATCH /projects/{slug} (name, bot_config, bot_context; writers; same validation as create) and DELETE /projects/{slug} (owner/admin; 409 while a round is running or scoring; cascades).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PATCH and DELETE match docs/api.md with handler tests
- [x] #2 make check passes; API restarted
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
PATCH /projects/{slug}: name, bot_config (normalizeBotConfig), bot_context ("" clears); create's validation reused; slug unchanged. DELETE /projects/{slug}: owner/admin; one statement refuses while a round is pending/running/scoring (409); FKs cascade; queued converse/score jobs find their rows gone and cancel. docs/api.md updated. Restarted api; DELETE answers 401 without a token.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Projects can be edited and deleted through the API. Verified with handler tests (rename, bot config, clear context, field errors, viewer 403, member 403, 409 with a pending round, delete after cancel cascades), -race, make check, and the restarted API.
<!-- SECTION:FINAL_SUMMARY:END -->
