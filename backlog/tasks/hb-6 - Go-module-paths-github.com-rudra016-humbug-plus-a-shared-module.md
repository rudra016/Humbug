---
id: HB-6
title: 'Go module paths: github.com/rudra016/humbug plus a shared module'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:10Z'
updated_date: '2026-12-05T11:21:09Z'
labels:
  - infra
  - api
  - runner
dependencies: []
priority: medium
type: chore
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The open-source runner must be go-installable and share code (LLM layer, adapters, jobs) with the API. Rename modules humbug/api and humbug/runner to github.com/rudra016/humbug/... and add a shared package both can import. Do this before hb-7 and hb-8 so there is no big rename later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One Go module at the repo root, github.com/rudra016/humbug; go.work and the per-app go.mod files removed; imports updated; make check passes
- [x] #2 packages/core exists as the home for code shared by the API and the runner, documented in AGENTS.md, plan.md and README
- [x] #3 API image builds from the repo root (docker build -f apps/api/Dockerfile .)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Changed from 'a shared Go module' to one root module: remote 'go install' ignores go.work and refuses modules with replace directives, so a separate shared module would break installing the open-source CLI. packages/core is a package directory inside the root module. Added .dockerignore. Restarted api and worker.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Go is now one module, github.com/rudra016/humbug, at the repo root (go.mod/go.sum moved up from apps/api; go.work and apps/*/go.mod removed). Imports rewritten to github.com/rudra016/humbug/apps/api/internal/... packages/core created for shared code (hb-7 llm, hb-8 adapters). Dockerfile builds from the repo root with a .dockerignore. Verified: go vet, builds of api/worker/migrate/runner, make check, docker build, api and worker restarted healthy.
<!-- SECTION:FINAL_SUMMARY:END -->
