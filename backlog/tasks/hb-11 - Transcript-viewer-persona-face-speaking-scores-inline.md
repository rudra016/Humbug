---
id: HB-11
title: 'Transcript viewer: persona face speaking, scores inline'
status: Done
assignee:
  - '@cursor'
created_date: '2026-12-05T11:30:13Z'
updated_date: '2026-12-05T11:31:53Z'
labels:
  - web
  - faces
dependencies: []
priority: high
type: feature
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Build the transcript viewer (plan.md section 8 v1, week 3) as a component in apps/web, previewed at /dev/transcript with fixture data. No API yet: the runs/scores endpoints come later, so code against the contract below and keep the fixtures in a file the real page can swap out.

Run contract (matches the runs and scores tables; hb-9 writes the same transcript shape):
  run: { id, persona: { id, archetype, name, face: 2|6|12|8 }, repeat_index, status: queued|running|done|failed|cancelled, transcript: Turn[], input_tokens, output_tokens, cost_microusd, error: string|null, started_at, finished_at }
  Turn: { role: "persona"|"bot", text: string, at: ISO time, latency_ms?: number (bot turns only) }
  scores: { validator: understanding|only_asked|same_actions|plain_language, verdict: PASS|FAIL|SAME|DIFFERENT|null, value: 1-5|null, reason, evidence: { turn?: number (index into transcript), quote?: string } }[]

Layout: persona turns carry the persona face (40px, from @humbug/faces, no new face art), bot turns are plain. Scores sit in a quiet header row (mono numbers, muted pass/fail tokens), and a score whose evidence.turn points at a turn marks that turn and shows the quote. Show status, tokens and cost in mono. Honest states: running (no scores yet), failed (show error), empty transcript.

Follow plan.md 3a and AGENTS.md section 6 UI rules: tokens only, no new colours, no icons in circles.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Component renders a run from the contract above; /dev/transcript shows at least a passing run, a failing run with evidence on a turn, a running run and a failed run
- [x] #2 Persona turns show the persona face at 40px from packages/faces; faces are not redrawn or changed
- [x] #3 Uses only globals.css tokens; no new colours, gradients or icon decorations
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
Claimed by @cursor. Starting transcript viewer with PersonaFace + inline scores.

TranscriptViewer + fixtures at /dev/transcript (pass, fail+evidence, running, failed). PersonaFace 40px on persona turns. Fixed hydration via UTC time format. make check; page 200; no new errors in web.log.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added TranscriptViewer for the runs/scores contract, previewed at /dev/transcript with four fixtures (pass, fail with turn evidence, running, failed). Persona turns use @humbug/faces at 40px; scores and mono cost/tokens in the header. Verified with make check and a clean /dev/transcript load.
<!-- SECTION:FINAL_SUMMARY:END -->
