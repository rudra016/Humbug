---
name: persona-testing
description: Test a chatbot, voice bot or LLM agent by having fresh agents play realistic users (a non-technical older user, an impatient one, one who answers in their own words, and so on) in multi-turn conversations, each run 3 times, then having separate agents score understanding, unasked actions and consistency. Works in any coding agent and on any model provider. Use when the user wants to test a conversational feature end to end, compare a bot before and after a prompt or flow change, or check how a bot copes with real users rather than scripted tests.
---

# Conversational persona testing

Caller agents play users and talk to a running bot through `scripts/converse.py`, three conversations per persona. Separate validator agents then score the transcripts. You, the agent reading this, run the round: you set it up, start the callers and validators, check their work and report.

## Callers and validators are fresh agents

Every caller and every validator is a **fresh agent** that sees only the prompt you give it and the files it names. Never play a caller yourself: you know what the bot should do, and a caller who knows that steers the bot. Start each one with the first of these your environment has:

1. **Your own sub-agent or task tool**, if you have one (Claude Code's Agent tool, for example, or any agent that can start a sub-agent with its own context).
2. **A headless run of a coding-agent CLI**, from the shell, one process per caller or validator. For example `claude -p "<prompt>"`, `codex exec "<prompt>"` or `gemini -p "<prompt>"`, or whichever agent CLI is installed. A caller needs permission to run `python3 .../converse.py`; a validator needs to read files in the workspace.
3. If neither is available, stop and tell the user: they can open a new chat per caller and paste its prompt.

**Models.** Use one capable chat model for every caller in a round (for example Claude Sonnet, GPT-4.1, Gemini or gpt-oss-120b), and the strongest model you have for validators. Keep the same models between rounds so before and after compare the same thing. Validators from a different model maker than the bot's own model are less likely to excuse its mistakes. Say which models you used in the report.

## Steps

### 1. Scope the round

Find out, from the user and the code:
- the feature or change under test, and what the bot must and must never do with it;
- how to reach the running bot (local server, staging URL, CLI) and whether it's running the code being tested;
- the test accounts or caller ids, and the facts behind each (records, settings, limits);
- state shared between conversations on one account (caches, rate limits, open sessions);
- what the harness can't reproduce (timers, audio, buttons, files).

Ask only what you can't find out. Never use real customer accounts.

### 2. Set up the workspace

Make a folder outside the repo (a scratch or temp directory), or one the user names. In it:

1. `bot.json`, following `references/adapter-config.md`. Secrets come from environment variables or `env_file`, never written into the file.
2. Smoke test it yourself: `start`, two `say`s and `end` with `scripts/converse.py`. Fix the config until replies print and an ending is detected. The first request after a server restart can be slow; this also warms it up.
3. `CALLER_INSTRUCTIONS.md` and `VALIDATOR_INSTRUCTIONS.md`, from `references/caller-instructions.md` and `references/validator-instructions.md`, with every `<...>` filled and absolute paths to `converse.py` and `bot.json`.
4. `PERSONAS.md`: 6 to 8 personas from `references/persona-archetypes.md`, matched to the feature. Always include a cooperative baseline and a non-technical user. Each has a run prefix (`p1`, `p2`, ...), a caller id, pinned first lines and decisions, and, below a line, the expected behaviour and account facts for validators.

### 3. Get the go-ahead

Show the user the persona list (one line each), the accounts, the models, and the cost: about one caller agent per account plus one validator per two personas, each persona run 3 times. Wait for their go before starting anything.

### 4. Run the callers

Start one caller agent per account. Personas sharing an account go to the same caller, run one after another. Different accounts run in parallel. Prompt:

```
First read <workspace>/CALLER_INSTRUCTIONS.md and follow it exactly.

PERSONA <prefix>
<the persona's caller part from PERSONAS.md, nothing below the line>

Report per the instructions.
```

When all are done, render: `python3 scripts/render.py <workspace>/transcripts <workspace>/rendered`. Check the summary: a run with errors, no turns, or "not ended" may need a rerun before validating.

### 5. Validate

Start validator agents, two personas each, in parallel:

```
Read <workspace>/VALIDATOR_INSTRUCTIONS.md and follow it. Validate <prefix> and <prefix> (3 runs each, rendered/<prefix>-r*.txt).
<each persona's brief, expected behaviour and account facts>
<anything that happened during this round they should know, e.g. "the server restarted before p4-r2">
```

Give them the callers' reports too, labelled as the callers' impressions.

### 6. Report

Give the user one table, then the issues:

| Persona | Understanding | Only did what was asked | Same actions across 3 runs |
|---|---|---|---|

List issues by severity, with run, line and likely source. Before calling something a bot bug, check it against the transcript and the code yourself; validators misattribute harness and data artifacts.

### 7. Fix and rerun

Let the user choose what to fix. After a fix, rerun the affected personas, plus the baseline as a regression check, with the briefs unchanged. Before rerunning, move `transcripts/` and `rendered/` into `round<N>/` (converse.py won't reuse a run name that has a transcript). Report before → after (`3/5 → 5/5`, `FAIL → PASS`, `DIFFERENT → SAME`). Make sure the bot is running the new code first.

## Gotchas

- **Unpinned lines make runs incomparable.** If runs differ because the caller said different things, pin those lines in the brief and rerun.
- **Two conversations on one account at once corrupt each other.** One caller per account, always.
- **Callers who know the expected behaviour steer the bot.** Expectations go to validators only, and you never play a caller.
- **Callers drift from the persona over three runs,** especially non-technical ones who start understanding jargon. Give them words they don't know and pinned replies.
- **A stale server tests old code.** Confirm the running build includes the change before every round.
- **Bot replies are non-deterministic.** Three runs show whether a behaviour is stable; one run proves little. Wording differences aren't failures; different actions are.
- **Harness limits look like bot bugs.** Tell validators what the harness can't do and what comes from test data.
- **Callers and validators can't ask the user questions.** Everything they need goes in the prompt or the instruction files.
- **Headless agent runs need permission up front.** A caller that stops to ask before running `converse.py` never finishes; allow that one command (and nothing broader) when you start it.
