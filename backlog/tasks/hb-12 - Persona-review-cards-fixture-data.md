---
id: HB-12
title: Persona review cards (fixture data)
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:30:14Z'
updated_date: '2026-12-05T11:32:43Z'
labels:
  - web
  - faces
dependencies: []
priority: medium
type: feature
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Persona review screen from plan.md section 6 step 4 (week 5 UI, built early on fixtures). Preview at /dev/personas. The personas API comes later; code against this contract (personas + persona_versions tables):
  persona: { id, archetype, name, face: 2|6|12|8, enabled, current_version, version: { brief, traits: object, unknown_terms: string[], source: generated|edited, created_at } }

Cards in a grid: face at 72px, name, archetype, the brief (clamped, expandable), unknown terms as small mono chips, a generated/edited mark and the version. Actions are UI-only for now (enable/disable toggle, edit brief inline with save/cancel, regenerate button that is visibly disabled with a 'coming soon' title). Keep state local; no server calls.

Use the 4 personas that exist in packages/faces only; the other 9 archetypes need new face art from the owner, so don't draw any.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 /dev/personas shows the 4 personas as cards with faces at 72px from packages/faces
- [x] #2 Enable/disable and inline brief editing work locally; editing marks the card as edited and bumps the shown version
- [x] #3 Uses only globals.css tokens; no new face art, colours or icon decorations
- [x] #4 make check passes and the page renders with no errors in .logs/web.log
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Claimed by @cursor after hb-11. Building persona review cards on fixtures at /dev/personas.

PersonaReviewGrid at /dev/personas with 4 fixture personas (72px faces). Local enable/disable + inline brief edit bumps version and marks edited. Regenerate disabled title=coming soon. Verified edit flow in browser; make check; clean web.log.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added persona review cards at /dev/personas with fixture data for the four existing faces. Local enable/disable and inline brief editing bump the version and mark source edited; regenerate is disabled as coming soon. Verified with make check and browser edit/save.
<!-- SECTION:FINAL_SUMMARY:END -->
