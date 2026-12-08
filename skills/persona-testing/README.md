# persona-testing: Humbug's method as a skill

Test a chatbot, voice bot or LLM agent with realistic users, from your own coding agent, on whatever model provider you use. This is the method Humbug runs for you, packed as an [Agent Skill](https://agentskills.io): plain markdown instructions plus two small Python scripts.

## Problem

Unit tests and scripted flows check that a bot gives the right answer to the line you expected. Real users don't say that line. They ramble, answer "nah, I already looked" instead of "no", ask a side question mid-task, change their mind, or don't know what "verification code" means. And an LLM bot that handled a conversation once may handle it differently the next time.

With this skill, fresh agents play those users against your running bot, three conversations per persona. Separate agents score the transcripts on three things:
- Did the bot understand?
- Did it do only what was asked?
- Did it take the same actions every run?

You get a table per round, and a before → after comparison when you change a prompt or flow.

## Install

Agents that support Agent Skills load it from their skills folder. To download it into the current folder:

```sh
npx degit rudra016/Humbug/skills/persona-testing persona-testing
```

Then move the folder:
- **Claude Code:** `~/.claude/skills/persona-testing` (all projects) or `.claude/skills/persona-testing` (one repo).
- **Codex, Cursor, Gemini CLI and other agents with skills:** that agent's skills folder (see its docs).
- **Any other agent:** keep the folder anywhere and say "Read persona-testing/SKILL.md and follow it to test my bot".

Or paste this prompt into your agent:

```
Install the persona-testing skill from https://github.com/rudra016/Humbug/tree/main/skills/persona-testing into your skills folder (or read its SKILL.md if you don't use skills), then use it to test my bot.
```

## Run it

Ask your agent to test the bot: "Use persona-testing to check the new refund flow in our support bot". It scopes the round with you and writes `bot.json`, the personas and the instructions. It shows you the plan and cost, and waits for your go. Then it runs the callers and validators and reports.

Callers and validators must be **fresh agents** that see only their own prompt. A caller who knows what the bot should do steers it. The skill starts them in one of two ways:
- **Your agent's own sub-agents**, where it has them. Claude Code's Agent tool is one.
- **A headless agent CLI from the shell**, one process each. For example `claude -p`, `codex exec` or `gemini -p`.

Any model provider works: Anthropic, OpenAI, Google, Groq, a local model, whatever your agent runs on. Use one capable model for callers and your strongest model for validators.

## What you need

- A bot you can reach turn by turn:
  - an HTTP endpoint;
  - a chat-completions API;
  - or anything you can wrap in a small script (WebSocket, SDK, CLI).
- Test accounts or caller ids with known data. Never real users.
- Python 3.8+ for the bundled scripts (standard library only).
- Cost: a round of 6 to 8 personas is about 4 to 6 caller agents and 3 to 4 validators, with each persona run 3 times.

## Example

A fictional utility company's billing assistant gained an LLM layer that answers questions between its scripted steps. Before turning it on, the team ran six personas, including this one:

> **p2: Walter, 78, doesn't follow technical words.** First message, exactly: "Hello, my grandson set this up for me and now I can't get in to pay my bill." He doesn't know what "portal", "link" or "verification code" mean, and he says so.

Round 1, as the validators scored it:

| Persona | Understanding | Only did what was asked | Same actions across 3 runs |
|---|---|---|---|
| p1 Cooperative, pays a bill | 5/5 | PASS | SAME |
| p2 Walter, non-technical | 3/5 | PASS | DIFFERENT |
| p3 Answers in own words | 3/5 | FAIL | DIFFERENT |
| p4 Never mind mid-task | 4/5 | FAIL | SAME |

Issues it found:
- Walter was twice told to "use the reset link in the portal" after he said he had no computer (medium; the prompt).
- In one of three runs, "nah, I'm good" to "shall I set up autopay?" was read as yes (high; the yes/no reader).
- After "never mind, my wife already paid it", the bot still emailed a payment link (high; the scripted flow).

After the fixes, the same briefs were run again:
- Walter went from 3/5 to 5/5, and from DIFFERENT to SAME.
- p3 went from FAIL to PASS.
- p4 went from FAIL to PASS.

## Skill or platform

The skill and Humbug use the same method. Use the skill when you want everything local and inside your agent. Use [Humbug](../../README.md) when you want it run for you:
- it analyses the bot and writes the personas;
- it runs rounds in the background with live progress;
- it shows transcripts with the personas' faces;
- it diffs rounds before and after a fix;
- it gives you shareable reports, and a recheck your coding agent can start.

## Files

- `SKILL.md`: the steps your agent follows.
- `scripts/converse.py`: starts a conversation, sends one user turn, or ends it, as set in a `bot.json` you write.
  - It sends HTTP requests only to the URLs in that file, or runs the command it names.
  - It writes transcripts and state to `transcripts/` next to `bot.json`.
- `scripts/render.py`: turns `transcripts/*.jsonl` into plain-text conversations and prints a summary per run. It makes no network calls.
- `references/adapter-config.md`: how to write `bot.json` for HTTP bots, chat-completions endpoints and command adapters.
- `references/caller-instructions.md`: the template every caller follows.
- `references/validator-instructions.md`: the validators' scoring rubric.
- `references/persona-archetypes.md`: persona types, what each one probes, and the brief format.
