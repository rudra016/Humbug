# bot.json: how converse.py reaches the bot

`scripts/converse.py` reads one JSON file that says how to start a conversation, send a turn and end it, and where the reply is in the response. Keep it in the test workspace, next to the transcripts.

## HTTP bots

```json
{
  "env_file": "../.env",
  "timeout_s": 60,
  "max_turns": 16,
  "headers": { "authorization": "Bearer ${BOT_API_KEY}" },
  "start": { "url": "http://localhost:3000/api/chat", "body": { "user": "{{caller}}", "message": "conversation started" } },
  "say":   { "url": "http://localhost:3000/api/chat", "body": { "user": "{{caller}}", "sessionId": "{{session}}", "message": "{{message}}" } },
  "end":   { "url": "http://localhost:3000/api/chat/end", "body": { "sessionId": "{{session}}" } },
  "response": {
    "reply": "messages[].text",
    "session": "sessionId",
    "ends": { "handoff": "HANDED OFF TO A PERSON", "closed": "BOT ENDED THE CONVERSATION" },
    "notes": { "expectsDigits": "bot wants digits only" }
  }
}
```

- `start`, `say`, `end`: each has `url`, optional `method` (default `POST`), optional `headers`, optional `body` (sent as JSON). Leave out `start` if the user speaks first; leave out `end` if there's nothing to close.
- Placeholders in any string: `{{caller}}` (the caller id given to `start`, such as a test account's phone or user id), `{{session}}`, `{{message}}`, `{{turn}}`, `{{run}}`. `"{{history}}"` on its own becomes the whole conversation as `[{"role": "user"|"assistant", "content": "..."}]`, for stateless chat APIs.
- `${NAME}` reads an environment variable. `env_file` (relative to bot.json) loads a `.env` file first. Never write a key into bot.json itself.
- `response` paths: dotted keys, `[0]` for one list item, `[]` for every item. An empty `reply` path means the whole body (for plain-text responses).
  - `reply`: the bot's lines.
  - `session`: read from any response that has it, then sent back as `{{session}}`.
  - `ends`: path → label. If the value is truthy, the conversation is over (hand-off, hang-up, closed chat), and the caller is told to stop.
  - `notes`: path → label, printed but not ending. `{value}` in the label is replaced by the value.
- `timeout_s` (default 60) per request. `max_turns` (default 20) caps caller turns per conversation.

### Stateless chat completion endpoint

```json
{
  "headers": { "authorization": "Bearer ${LLM_API_KEY}" },
  "say": {
    "url": "http://localhost:8000/v1/chat/completions",
    "body": { "model": "my-bot", "messages": "{{history}}" }
  },
  "response": { "reply": "choices[0].message.content" }
}
```

To include a system prompt, have a small `command` adapter (below) build the messages.

## Anything else: command adapter

For WebSocket bots, SDKs, in-process test harnesses or a bot that needs setup per turn, write a small script and let converse.py call it once per event:

```json
{ "adapter": "command", "command": ["node", "bot-turn.js"], "response": { "reply": "reply", "ends": { "done": "BOT ENDED THE CONVERSATION" } } }
```

The script runs from bot.json's folder, gets one JSON object on stdin:

```json
{ "event": "start" | "say" | "end", "run": "p1-r1", "caller": "user-123", "session": "abc", "message": "hi", "history": [], "turn": 1 }
```

and prints one JSON object (or plain text) to stdout, which the `response` paths read. A non-zero exit is logged as an error. Keep the session in the bot or in a file the script owns.

## Check it before any caller uses it

```sh
python3 scripts/converse.py -c <workspace>/bot.json start smoke-1 <test-caller-id>
python3 scripts/converse.py -c <workspace>/bot.json say smoke-1 "hi, what can you help me with?"
python3 scripts/converse.py -c <workspace>/bot.json end smoke-1
```

Each reply should print `BOT:` lines and a status line. `[no reply from the bot]` usually means the `reply` path is wrong; look at `raw` in `transcripts/smoke-1.jsonl`.
