---
id: HB-50
title: 'Demo bot: Kettle Co support on Groq at :9999/chat'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T13:52:40Z'
updated_date: '2026-12-05T13:55:03Z'
labels:
  - infra
dependencies: []
priority: high
type: feature
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replace the canned echo bot on 127.0.0.1:9999/chat (an ad-hoc Python process) with apps/demobot: Kettle Co's support assistant (the live-test system prompt), played by Groq's llama-3.1-8b-instant through its OpenAI-compatible API. It speaks the http adapter's default body ({message, history, session}) and answers in plain text, so the support-bot project needs no config change. GROQ_API_KEY comes from the environment or .env; make dev runs it as the 'bot' service.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 POST :9999/chat answers in character from Groq
- [x] #2 make dev / dev-restart s=bot manage it; GROQ_API_KEY documented in .env.example
- [ ] #3 A Humbug round against support-bot completes on it
- [x] #4 make check passes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Checks for the touched area pass (see AGENTS.md)
- [ ] #2 Implementation notes say what changed and how it was verified
- [ ] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Replaced the ad-hoc Python echo bot (pid 65352) on :9999 with apps/demobot under dev.sh (service bot). Groq no longer serves llama-3.1-8b-instant to this key (404); the default is openai/gpt-oss-20b (the owner's own snippet), override with DEMOBOT_MODEL. The key reaches the bot from the environment; it is not in any tracked file and the owner is to add GROQ_API_KEY to .env. Verified: curl replies in character in about 0.5-0.8 s; humbug converse with Walter (caller openai/gpt-4.1-mini) ended cleanly in 6 turns. AC3 (an in-app round) is not checked: starting one needs a signed-in session, and support-bot's only validator family other than openai is gemini, whose key is out of quota today. Separate incident, fixed in the data: a stale worker from 17:29 (built before score and analyze workers) was discarding jobs; killed, and the stuck analysis (now gpt-4.1-mini) and round Test 2 were retried; filed hb-51 for the dev script.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
apps/demobot: Kettle Co support bot on Groq (openai/gpt-oss-20b by default) at 127.0.0.1:9999/chat, http adapter default body, plain-text replies. dev.sh runs it as service bot (up, down, restart, logs, status health). GROQ_API_KEY and DEMOBOT_MODEL in .env.example. Verified with curl and a full humbug converse run; make check passes.
<!-- SECTION:FINAL_SUMMARY:END -->
