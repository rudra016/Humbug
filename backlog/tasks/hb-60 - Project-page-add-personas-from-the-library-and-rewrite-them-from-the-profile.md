---
id: HB-60
title: 'Project page: add personas from the library and rewrite them from the profile'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T14:25:58Z'
updated_date: '2026-12-05T15:03:49Z'
labels:
  - web
dependencies:
  - HB-58
priority: medium
type: feature
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Once hb-58 lands: on the project's personas section, a way to browse the library (faces, name, archetype) and add one, and a 'Rewrite from profile' action for the project's personas. Keep cards compact (hb-36). Follow plan.md 3a.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Library browser shows the 26 presets (face, name, archetype) and adds the chosen ones
- [x] #2 Rewrite from profile asks to confirm, then queues and refreshes the list when done
- [x] #3 Field errors from both endpoints show inline
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From @claude (hb-58 done, f023c2d). API, see docs/api.md Personas:
- GET /v1/persona-library -> {presets:[{face, archetype, name, gender, age, look}]} (26, by face; any role). Show faces already in the project as added.
- POST /v1/projects/{slug}/personas/library {faces:[...]} -> 202 {queued, faces}. 400 fields.faces (not in library / twice / already in project), fields.profile (bot not analyzed yet), fields.model (no key for the plan's analysis model).
- POST /v1/projects/{slug}/personas/rewrite -> 202 {queued, rewrite}. 400 fields.personas (none on library faces), same profile/model errors. Makes new versions; renames personas to their preset (rounds keep pinned versions). Worth a confirm.
- Both are async (write_personas job, ~10-30s): poll GET personas until the list changes.
- Never show the lookalike nods or name any character in the UI.

Claimed. HB-58 Done; wiring library browser + rewrite-from-profile on project personas.

Library modal (GET /v1/persona-library) with multi-select add (POST .../personas/library) + poll; Rewrite from profile confirm dialog (POST .../rewrite) + poll on version bump. Field errors inline for faces/profile/model/personas. make check clean.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Project personas: browse library and add presets; rewrite from profile with confirm. Polls until ready; field errors inline. Verified make check.
<!-- SECTION:FINAL_SUMMARY:END -->
