---
id: HB-25
title: 'Validators: understanding, only-asked, plain-language, same-actions'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:34Z'
updated_date: '2026-12-05T12:10:00Z'
labels:
  - api
dependencies: []
priority: high
type: feature
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
New package packages/core/validate: the four validators from docs/api.md (Scores), ported from the skill's validator instructions. One llm call per validator with JSON-schema output; prompt versions ('only_asked@1'); input is project name, the persona's full brief and expected behaviour, unknown terms and transcript(s), never another validator's answer. Output maps onto the Score shape (value/verdict, reason, findings with turn/quote/note/severity, actions, runs). Per-run validators plus same_actions over a persona's done runs. Unit tests with a fake model.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Validate(run) returns understanding, only_asked and plain_language scores; SameActions(runs) returns SAME/DIFFERENT with per-run actions
- [x] #2 Prompts, schemas and prompt versions live in the package; a bad or refused model answer is an error, not a score
- [x] #3 Unit tests with a fake model; make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
packages/core/validate: Run (understanding, only_asked, plain_language concurrently, one Result each), Same (same_actions over 2+ runs), One. Prompts ported from the skill's validator instructions with a shared preamble (known harness limits, severity scale, plain one-sentence reason); schemas strict (closed objects, all required) and named so evidence fields sort before the verdict. Out-of-range understanding, unknown verdicts, empty reasons and non-JSON are errors; findings with a bad turn keep the note but drop the turn; unknown severity becomes medium. Evidence marshals to the docs/api.md Score.evidence shape; docs now note finding.run for same_actions.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added packages/core/validate with the four validators, prompt versions @1 and strict JSON schemas. Verified with unit tests against a fake model (scores and evidence, partial failure, bad answers, same-actions mapping, schema strictness), -race, and make check. Real-model behaviour is hb-26's golden set.
<!-- SECTION:FINAL_SUMMARY:END -->
