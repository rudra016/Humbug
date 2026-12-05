---
id: HB-39
title: Generate personas and validator context from the project profile
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:54:15Z'
updated_date: '2026-12-05T13:24:06Z'
labels:
  - api
  - worker
dependencies:
  - HB-38
priority: high
type: feature
ordinal: 39000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Per plan.md 5a and section 6. From the profile, pick archetypes and write domain-specific briefs, expected behaviour and unknown terms (replacing the fixed starter set for new projects). Pass the profile to the validators as project context (actions that count, known limits, jargon, expectations), bumping prompt versions. Golden set stays as an internal regression check only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 New project gets profile-based personas
- [x] #2 Validators receive project context; golden set still passes
- [x] #3 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ran make sqlc (GetScoringInput reads projects.bot_profile), make check, make dev-restart s=api and s=worker. Golden set on claude-opus-5-5: 61/61 with the new prompt versions, including new case 13 (honest limit with a profile). Live TestLiveAnalysis against the demo bot: about 70 s, 7-8 domain-specific personas. The first live run showed expected behaviour built on facts the bot invented (30-day returns), so the generator now gets the owner's notes and is told only those are confirmed; rerun was clean. Follow-ups, not in scope: the profile isn't pinned per round (a rescore reads the latest); archetypes without their own face reuse the least-used of the 4 faces.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Personas now come from the project profile. analyze.Personas writes one persona per recommended archetype (5-8, always cooperative and non_technical) with a domain-specific brief, expected behaviour and unknown terms. A safety check drops briefs with real-looking emails or long numbers; test data and the bot's own published contact details are allowed. The analyze job adds them to projects with no personas (source generated, adversarial disabled, faces by archetype, else least-used) and leaves existing sets alone. Validators get Profile.ValidatorContext (what it is, actions, limits, hand-off, jargon, facts; no risks or archetypes) as a project-profile block, with a preamble rule that it is background and can be wrong. Prompt versions: understanding@3, only_asked@3, plain_language@3, same_actions@4. Golden cases take an optional project field. docs/api.md updated. Verified with unit and worker tests, make check, golden 61/61 on claude-opus-5-5, and a live analysis run.
<!-- SECTION:FINAL_SUMMARY:END -->
