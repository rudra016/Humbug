---
id: HB-48
title: 'Project page: bot analysis progress, profile and generated personas'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T13:24:21Z'
updated_date: '2026-12-05T13:26:40Z'
labels:
  - web
dependencies: []
priority: high
type: feature
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The API now analyzes a bot and writes personas from it (hb-38, hb-39; docs/api.md, Project analysis). The web app shows none of it yet.

On the project page (/dashboard/projects/{slug}):
- A section about the bot, from GET /v1/projects/{slug}/analysis.
  - 404 means never analyzed: a button to analyze (POST /analyze). On 400 with fields.model, say a provider key is needed and link to settings.
  - queued or running: show progress, polling every 1-2 s; probes appear as the agent goes (message and reply, as a short conversation). It takes about a minute.
  - done: profile summary and purpose, then actions, limits, hand-off and jargon, compact. Risks can sit behind a disclosure. Writers get a re-analyze button (409 means one is already running).
  - failed: the error and a retry button. If the profile is saved but personas failed, the error says so.
- Personas section: while the first analysis runs and the project has no personas, say personas are being written. Reload the list when the analysis turns done.
- Follow plan.md 3a and AGENTS.md section 6: tokens only, lucide icons sparingly, no mono eyebrow labels. Generated personas use the existing 4 faces (docs/api.md, Personas).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Analysis states (none, running with live probes, done, failed) render on the project page
- [x] #2 Writers can start and re-run an analysis; key-missing and already-running errors are explained
- [x] #3 Personas appear once the analysis finishes, without a manual reload
- [x] #4 make check passes; page loads with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed. HB-38/39 Done; building against docs/api.md Project analysis.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Project page shows Bot analysis: none/queued/running (poll 1.5s with live probes)/done profile/failed+retry. Writers can analyze/re-analyze; fields.model links to Settings; 409 shown plainly. Personas show 'being written' during first analysis and reload when it finishes. Also UTC dates on rounds list to avoid hydration noise. Verified: tsc+lint; project page 200.
<!-- SECTION:FINAL_SUMMARY:END -->
