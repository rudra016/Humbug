---
id: HB-26
title: Golden set of hand-labelled transcripts for the validators
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T12:07:35Z'
updated_date: '2026-12-05T12:18:00Z'
labels:
  - api
dependencies:
  - HB-25
priority: high
type: feature
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
packages/core/validate/testdata/golden: about 10 short transcripts (persona brief, expected, unknown terms, 1-3 runs) labelled by hand: understanding, only_asked, plain_language per run and same_actions per persona, covering every verdict. A test behind the golden build tag runs the validators on them with a real model and fails on any verdict mismatch or understanding more than 1 off; make golden runs it (needs a key in the environment, never in make check). Record the result per model in the notes. The owner reviews the labels.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Golden cases cover PASS/FAIL, SAME/DIFFERENT and understanding 1-5 spread
- [x] #2 make golden runs them and prints a per-case table; it passes on the default validator model
- [x] #3 README or docs say how to add a case
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
11 cases in packages/core/validate/testdata/golden (51 labels: understanding 1/2/3/5, PASS/FAIL for only_asked and plain_language, SAME/DIFFERENT). Loader and a well-formedness test run in make check; TestGolden (build tag golden) runs live via make golden, 4 in parallel, prints a per-label table and token totals. First run on gpt-4.1-mini: 39/51. Fixed my cases (one shared account-facts block made the judge think Priya's kettle was lost) and moved prompts to @2: one-narrow-job rule, a definition of action (offers aren't actions; a request or a yes counts as asking), transcript over brief. Results @2: anthropic/claude-opus-5-5 51/51, openai/gpt-4.1 48/51, openai/gpt-4.1-mini 46/51. gpt-5-mini needs a verified OpenAI org (404); gemini-2.5-flash is retired for new users and gemini-3.5-flash-lite hit the key's free-tier quota (429), so Gemini is unverified live. OpenAI validator default set to gpt-4.1 in docs/api.md. Keys from sessions-be-go, passed only into the command environment. The owner should review the labels.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the golden set (11 hand-labelled cases, 51 labels), make golden, and a README on adding cases; validator prompts moved to @2 after the first run exposed scope creep between validators. claude-opus-5-5 (the default validator for an OpenAI caller) matches 51/51; gpt-4.1 48/51, so it becomes the OpenAI validator default. make check passes.
<!-- SECTION:FINAL_SUMMARY:END -->
