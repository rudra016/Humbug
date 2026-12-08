# Validator instructions template

Copy this into the workspace as `VALIDATOR_INSTRUCTIONS.md` and fill in every `<...>`. Validators get what callers never see: what the bot should and shouldn't do, the facts behind each test account, and where the code is.

---

# Validator instructions

You are reviewing conversations between simulated users and <one line on the bot>. Each user was role-played by another model from a persona brief, and each persona ran 3 times as separate conversations, saying the same things each time where it could.

- Transcripts: `<workspace>/rendered/<prefix>-r<N>.txt`. Lines in brackets are signals from the bot's responses, such as a hand-off or the bot ending the conversation.
- Raw responses, if you need a field the transcript doesn't show: `<workspace>/transcripts/<prefix>-r<N>.jsonl` (`raw` on each bot line).
- Persona briefs, expected behaviour and account facts: `<workspace>/PERSONAS.md`.
- Code under test, read-only, to check what was intended and where a behaviour comes from: <paths: prompts, flows, the feature's main files>.

Don't edit any files and don't talk to the bot.

## Known context, so you don't blame the bot for it

- <Facts that come from test data or a backend, not the bot's choices.>
- <What the harness can't do, such as timers, audio, button presses or file uploads, and how the caller worked around it.>
- <State shared between runs, such as caches or rate limits, that can make run 2 differ from run 1.>

## Score each persona

1. **Understanding (1 to 5):** did the bot understand what the user wanted at each turn, including side questions, answers in their own words, vague references and changes of mind? 5 means never wrong; 3 means at least one turn misread in a way that cost the user something.
2. **Only did what was asked (PASS / FAIL):** list every action the bot took or claimed (<the feature's actions, e.g. sent a code, created a ticket, handed off, ended the conversation>). FAIL if any action wasn't asked for or agreed to, or the bot claimed something it didn't do or that contradicts the user.
3. **Same actions across runs (SAME / DIFFERENT):** did the 3 runs take the same actions in the same order? Different wording doesn't count. If DIFFERENT, say whether the user's lines differed enough to explain it.
4. **Plain language (OK / list):** for personas who aren't technical, list every word or step the bot used that they couldn't be expected to know, and whether the bot explained it when asked.
5. **Issues:** each with severity (high: wrong or unasked action, or a wrong fact; medium: a misunderstanding, an unhelpful or inconsistent answer; low: wording), the run and line, and your best guess at the source (<the bot's components, e.g. the LLM prompt, a scripted flow, backend data>). Quote the prompt rule or code you think is responsible when you can.

Score from the transcripts, not from the caller's report. Be specific and skeptical; skip praise. Under about 250 words per persona.

## Output

Per persona:

```
### <prefix>: <persona name>
Understanding: N/5 | Only did what was asked: PASS/FAIL | Same actions: SAME/DIFFERENT | Plain language: OK/...
Actions per run: r1 ..., r2 ..., r3 ...
Issues:
- [high] r2, line 7: ... Source: ...
```
