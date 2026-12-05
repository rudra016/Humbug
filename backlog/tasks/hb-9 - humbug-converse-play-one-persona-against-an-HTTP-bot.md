---
id: HB-9
title: 'humbug converse: play one persona against an HTTP bot'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:11Z'
updated_date: '2026-12-05T11:47:29Z'
labels:
  - runner
dependencies:
  - HB-6
  - HB-7
  - HB-8
priority: medium
type: feature
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week 2 milestone from plan.md: a CLI command that runs one conversation locally with a persona brief, a caller model and an adapter, and prints the transcript.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 humbug converse --persona <file> --bot <config> plays a full conversation and prints the transcript
- [x] #2 Provider keys read from the environment only
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Transcript contract shared with hb-11 (web): runs.transcript is an array of { role: "persona"|"bot", text, at: ISO time, latency_ms? (bot turns) }. --out JSON must use this shape.

Conversation loop in packages/core/converse (Run), so the hosted worker can reuse it; humbug converse in apps/runner is a thin wrapper. Ported from the reference skill: caller instructions as the system prompt, PERSONAS.md brief format (validator part below --- never reaches the caller, Caller id: line used as {{caller}}), notes passed to the caller as [note: ...], stop on bot end signal, turn cap with a last-turn wrap-up warning, two empty replies in a row stop the run, end is always sent (also on Ctrl-C). The caller answers with structured output {message, hang_up}. Makefile: check now also runs apps/runner tests. Not run against a live model or bot: no provider key is set in .env, so the first live conversation is still to do.

Follow-up: bot errors now include the start of the response body (a bare 'HTTP 404' hid OpenAI's 'model deprecated' message). Live run done 2026-12-05 with the owner's OpenAI key from sessions-be-go: caller gpt-4.1-mini as Walter (p2) against a gpt-4.1-mini chat_completions bot; 5 persona turns, ended by the persona, run JSON matches the hb-11 contract. Note: gpt-4.1-nano (sessions-be-go's OPENAI_LLM_MODEL_FAST) is deprecated and returns 404.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
humbug converse --persona <file> --bot <config> [--caller --model --about --channel --max-turns --run --caller-id --out] plays one persona against a bot and prints the transcript live, then a summary (how it ended, persona turns, caller tokens). --out writes the run JSON in the hb-11 transcript contract. Provider keys are read only from ANTHROPIC_API_KEY / OPENAI_API_KEY / GEMINI_API_KEY (first one set wins unless --caller is given); bot config ${NAME} reads the environment, then env_file. Verified: 9 converse package tests (full conversation, persona speaks first, bot ends, turn cap, bot error, silent bot, caller error, persona parsing, hidden part never sent) and 3 CLI tests including an end-to-end run through the real CLI against a fake Anthropic API and a fake bot, checking stdout, env_file and the --out JSON. go test -race and make check pass. Live run pending a provider key.
<!-- SECTION:FINAL_SUMMARY:END -->
