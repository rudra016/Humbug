---
id: HB-8
title: 'Bot adapters: HTTP template and chat-completions'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-05T11:15:11Z'
updated_date: '2026-12-05T11:36:01Z'
labels:
  - api
dependencies:
  - HB-6
priority: medium
type: feature
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Adapters that send one persona turn to the target bot and return its reply (plan.md section 4, Bot adapters 1 and 2). Lives in the shared Go module from hb-6.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 HTTP adapter: request template with {{message}} and {{history}}, headers, and a response path to extract the reply
- [x] #2 Chat-completions adapter for OpenAI-compatible endpoints
- [x] #3 Connection test function used by the project settings page
- [x] #4 Tests with httptest servers
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Checks for the touched area pass (see AGENTS.md)
- [x] #2 Implementation notes say what changed and how it was verified
- [x] #3 Only this task's files are committed, message starts with the task id
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ported the reference skill's bot.json (roro-ai-toolkit/skills/rudra016/conversational-persona-testing, adapter-config.md and converse.py) into packages/core/bot: same placeholders, path syntax, ends/notes, session handling and history semantics, so the skill's bot.json files load ("adapter" accepted as an alias for "type"). Additions: a top-level url plus a default say body for the minimal {type, url} config the web form stores; URL placeholders are escaped; ${NAME} resolves only through Options.Env (hosted code must never pass the server environment); Options.DenyPrivateNetworks blocks loopback/private/link-local/CGNAT addresses at dial time (for anything on our servers). The command adapter returns ErrCommandAdapter for now (runner-only). The API endpoint and the switch of project validation to bot.New are filed separately. No API code changed, so no dev-restart.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
packages/core/bot: New(bot_config, Options) for http (start/say/end templates with {{message}} {{history}} {{session}} {{caller}} {{run}} {{turn}}, headers, response.reply/session/ends/notes paths) and chat_completions (OpenAI-compatible, system prompt plus full history each turn, model and params, /chat/completions appended when missing). Bot.Open, then Conversation.Say/End/History/Over, with turn cap, end signals and per-request timeouts. Check(ctx, bot, message) runs start/say/end and returns a CheckResult with per-step status, latency, reply, raw body and a plain-language problem (for example, the reply path matched nothing). Verified with 13 httptest tests (skill bot.json example end to end, the minimal web-form config, chat-completions roles, secrets and no expansion of persona text, URL escaping, non-2xx keeps the body, timeout, private-network guard, turn cap, config rejection, paths, Check ok/wrong path/unreachable). go test -race and make check pass.
<!-- SECTION:FINAL_SUMMARY:END -->
