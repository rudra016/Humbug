# Humbug API (v1)

The contract between the Go API (`apps/api`) and the web app (`apps/web`). The API owner (`@claude`) keeps this file current; change it in the same commit as the endpoint. Endpoints marked *(hb-N)* are not built yet: code against the shape, use fixtures until the task is Done.

## Basics

- Base URL `NEXT_PUBLIC_API_URL` (local `http://localhost:8080`). Every `/v1` route needs `Authorization: Bearer <Clerk session token>`. A coding agent uses a project API token instead (`Bearer hb_...`, see API tokens), which reaches only a few routes of one project. Server code uses `apiGet` / `apiPost` in `apps/web/src/lib/api.ts`; browser code (only for streaming) gets the token from Clerk's `getToken()`.
- Everything is scoped to the caller's **active workspace** (Clerk organization). No active workspace → `409 {"error": "no active workspace: ..."}`.
- Roles: `owner`, `admin`, `member` can write; `viewer` gets `403` on writes. Provider keys need `owner` or `admin`.
- Errors: `{"error": "sentence"}`, and for validation `400 {"error": "...", "fields": {"field": "problem"}}`.
- On the first request of a session the API copies the user and workspace from Clerk. If Clerk can't be reached that is `502` "could not load your account from the auth provider"; if our database fails (down, or migrations not run) it is `503` "the database isn't ready: check that it's reachable and migrations have run" (hb-124).
- Times are RFC 3339 UTC strings. Ids are UUIDs except users and workspaces (Clerk ids).

## Me

`GET /v1/me` → `{user_id, workspace_id, role}`

## Projects

`Project`: `{id, name, slug, bot_config, bot_context, bot_profile, created_by, created_at, updated_at}`

- `GET /v1/projects` → `{projects: Project[]}`
- `POST /v1/projects` `{name, bot_config, bot_context?}` → `201 Project`. `bot_config` follows `packages/core/bot` (the skill's bot.json, or `{"type": "http"|"chat_completions", "url": ...}`; bots behind a login: Bot auth below). A credential written out in full in a header or a request body (a field named like authorization, api key, token, secret, password, cookie or credential, without `${NAME}` or `{{...}}`) is `400 fields.bot_config`: store it as a bot secret.
- `GET /v1/projects/{slug}` → `Project`
- `PATCH /v1/projects/{slug}` `{name?, bot_config?, bot_context?}` → `Project` (writers). Same validation as create; the slug never changes. Rounds already run keep the bot they ran against; the next round uses the new config.
- `DELETE /v1/projects/{slug}` → `204` (workspace owners and admins). Deletes the project with its personas, rounds, runs and scores, and cancels its queued runs. `409` while a round is in progress (pending, running or scoring): cancel it first. `bot_context: ""` clears the context.
- `POST /v1/projects/{slug}/check` `{message?}` → `200 CheckResult` (writers). `CheckResult`: `{ok, problem?, suggested_body?, steps: [{event: "login"|"start"|"say"|"end", status, latency_ms, first_word_ms?, events?, reply, ended?, notes?, error?, raw?}]}`. `first_word_ms` and `events` are set when the reply was streamed (Streaming replies below). `reply_path` is set when the config has no `response.reply` and Humbug found the reply in a JSON answer itself.

With no `say` step in the config, an HTTP bot is sent `{"message", "history", "session"}`. When the bot turns that down (HTTP 400, 415, 422 or 500), the check tries the shapes chat APIs commonly expect, one fresh conversation each, for up to 45 seconds: `{"message"}` alone, `{"input"}`, `{"query"}`, `{"prompt"}`, `{"question"}`, `{"text"}`, `{"content"}`, then `{"messages": [the conversation]}` (hb-153). The first one the bot answers with a reply (not an error object) comes back as `suggested_body: {body, reply, status}`, where `body` is the template to save as `say.body` (for example `{"input": "{{message}}"}`), and `problem` says so. Nothing is tried when the config sets `say`, for other bot types, or for other errors.

With no `response.reply`, a JSON object answer's reply is the first non-empty string at `reply`, `response`, `answer`, `output`, `text`, `message`, `content`, `choices[0].message.content`, `data.reply`, `data.response`, `data.answer`, `data.text` or `data.message`; with none of those, the whole body (hb-127). A plain-text answer is the reply as is. Setting `response.reply` turns the guess off.

Likewise (hb-129), with no `response.session` the first non-empty string at `session`, `session_id`, `sessionId`, `conversation_id`, `conversationId` or `thread_id` is sent back as `{{session}}` on the next turn (Humbug opens each conversation with its own random id until then). With no `response.ends`, a boolean `true` at `handoff`, `handed_off`, `escalated`, `human_handoff` or `transfer_to_human` ends the conversation as "handed off", and at `conversation_ended`, `end_conversation` or `ended` as "ended"; strings and `false` never do. Both apply to streamed events too. A failing bot is `ok: false` with `problem`, still `200`. A `${NAME}` with no bot secret is named in `problem`. Secret values and tokens are `[redacted]` in every step.

### Streaming replies

A bot that answers as server-sent events is read as a stream with no extra config (hb-118): a `text/event-stream` response, or a `text/plain` one that starts with `data:` or `event:`.

- Each `data:` line is one event, JSON when it parses. `[DONE]` or the end of the body ends the reply.
- An event's text is found at `response.stream.text` if set, else `response.reply`, else the first of `choices[0].delta.content` (OpenAI), `delta.text` (Anthropic), `delta` (OpenAI Responses, Vercel AI SDK, custom), `text`, `content`, `token`, `message`. The first path that yields text is kept for the rest of the stream, so a closing event that repeats the answer isn't added twice. The texts are joined into one reply.
- `session`, `ends` and `notes` are read from every event, so a closing `{"handoff": true}` still ends the conversation.
- Overrides in `response.stream`: `text` (path per event), `event` (only events with this `event:` name give text), `done` (a `data:` value, an event name, `path=value` or a path that ends the reply early), `idle_ms` (default 30000: a stream with no line for that long fails with "the bot's stream went quiet for 30s").
- `chat_completions` bots are sent `"stream": true`; `params: {"stream": false}` turns it off, and a server that answers in one piece is read as before.
- Run transcripts' bot turns, analysis probes and check steps carry `first_word_ms` (when the first text arrived) beside `latency_ms` (the whole reply) for streamed replies.

The demo bot's `http://127.0.0.1:9999/chat/stream` is Kettle Co streamed: `{"type": "http", "url": "http://127.0.0.1:9999/chat/stream"}` is the whole config.

### WebSocket bots

`"type": "websocket"` with a `ws://` or `wss://` `url` (hb-119). Library: `github.com/coder/websocket`.

```json
{"type": "websocket", "url": "wss://bot.example.com/chat/ws",
 "headers": {"Authorization": "Bearer ${BOT_KEY}"},
 "say": {"body": {"type": "user_message", "text": "{{message}}"}},
 "response": {"stream": {"done": "type=turn_end", "quiet_ms": 2000}}}
```

- One connection per conversation, opened when it starts and closed when it ends. `headers` (with `${NAME}` and `{{token}}`) go on the handshake, which passes the private-network guard. `auth.login` runs first and needs its own `http(s)` `url`; a `401` handshake means one new login and one more try. Without `auth`, a `401` is the usual sign-in problem; a `404` is the wrong-path problem; a plain HTTP answer says the URL isn't a WebSocket.
- `start.body` (optional) is sent right after connecting; `say.body` is the frame sent each persona turn (default `{"message": "{{message}}", "session": "{{session}}"}`); `end.body` (optional) is sent before closing. A body that fills to a string is sent as a text frame, anything else as JSON.
- Frames that come back are read like streamed events: the same text paths, and `session`, `ends` and `notes` from every frame. A frame with no text (a typing indicator) adds nothing. Each frame's text is a line of its own (lines are joined with spaces), except delta frames (`delta`, `delta.text`, `token`, `choices[0].delta.content`), which are joined like a stream.
- A turn ends on a done frame: `response.stream.done` (the frame's text, `path=value` such as `type=done`, or a path to a truthy value), else, with none set, `[DONE]`, a `type` or `event` of `done`, `end`, `complete`, `completed`, `message_end`, `turn_end`, `response.completed` or `response.done`, or `done`/`final`/`is_final: true`. Without a done frame, the turn ends once the bot has said something and then sent nothing for `response.stream.quiet_ms` (default 2000); a typing frame alone doesn't start that clock. The bot's `timeout_s` still caps the turn.
- Frames before the first persona message are the greeting (timed from opening the connection); with no frame for `quiet_ms` there is none. Frames that come after a turn has ended are read only for `session` and `ends`.
- A connection that is closed, or drops before the bot answers, is re-dialled once and the frame sent again; if it drops again the run fails with "the bot's WebSocket closed (code N)".
- `latency_ms` runs to the turn's last frame (not the quiet gap after it); `first_word_ms` to the first frame with text. Check steps show the greeting as `start`.

The demo bot's `ws://127.0.0.1:9999/chat/ws` is Kettle Co over a WebSocket: it greets, then answers each frame with `{"type":"typing"}`, the answer in one or two `{"type":"message","text":...}` frames and `{"type":"done","handoff":false}`. `{"type": "websocket", "url": "ws://127.0.0.1:9999/chat/ws"}` is the whole config.

### Bot auth and secrets

Bots behind a key or a login (hb-107). A static key goes in a header that reads a secret: `"headers": {"X-Api-Key": "${SHOP_KEY}"}`. A bot that needs a login first gets `auth`:

```json
{
  "type": "http",
  "url": "https://shop.example.com/chat",
  "headers": {"Authorization": "Bearer {{token}}"},
  "auth": {
    "login": {"url": "https://shop.example.com/auth/login", "body": {"client_id": "humbug", "client_secret": "${SHOP_CLIENT_SECRET}"}},
    "token": "access_token",
    "expires_in": "expires_in"
  }
}
```

- `auth.login` is a request like `start` (url, defaulting to the bot's; method; headers; body). Each conversation logs in once, before anything else, with its own cookie jar, so runs never share a session.
- `auth.token` is the path to the token in the login reply; it is sent wherever the config says `{{token}}`. Leave it out for a cookie session: cookies the login sets are kept for the conversation either way (also without `auth`).
- `auth.expires_in` (optional) is the path to the token's lifetime in seconds; the conversation logs in again 15 s before it runs out. Any `401` from the bot also triggers one new login and one retry of that request.
- A failed login ends the conversation; the check reports it as its `login` step. The check, runs and analysis probes explain a sign-in failure with the same sentence: "Humbug couldn't log in to the bot (...). Check the login URL, its body and the secrets it uses."; for a `401` or `403` from a bot with no `auth`, "The bot needs a sign-in (HTTP 401). Set up Authentication in Edit bot."; for one that still refuses after logging in, "The bot turned Humbug away after logging in (HTTP 401). Check that a header sends the login's {{token}}, or that the login sets a session cookie."
- A `404` or `405` is explained the same way, with the request's path (never its query): "The bot doesn't accept POST at / (HTTP 405). Check the URL's path: chat endpoints usually end in one, such as /chat." or "Nothing answers at /v1/chat on the bot (HTTP 404). Check the URL's path, such as /chat." (hb-126).
- While `bot_config` uses a `${NAME}` with no secret, `POST .../analyze`, `POST .../rounds` and `POST .../rounds/{id}/recheck` answer `400` with `fields.bot_config` ("The bot config uses ${SHOP_CLIENT_SECRET}, which this project has no secret for. Add it under the bot's secrets."), and the check reports the same problem.
- A bot that signs in (`auth.login`, or any `${NAME}`) is not analysed when its project is created: start the analysis with `POST .../analyze` once Test connection passes.
- `${NAME}` reads the project's bot secret `NAME`, never the server's environment. The local runner reads its own environment instead.
- Secret values and tokens are replaced with `[redacted]` in replies, raw responses, transcripts and check results, in case a bot echoes them.

Bot secrets are stored encrypted (like provider keys) and never returned:

- `GET /v1/projects/{slug}/bot-secrets` → `{secrets: [{name, updated_by, updated_at}], used: ["SHOP_CLIENT_SECRET"], missing: []}` (any member). `used` lists the `${NAME}`s in `bot_config`, `missing` those with no secret.
- `PUT /v1/projects/{slug}/bot-secrets/{NAME}` `{value}` → `{name, updated_by, updated_at}` (owners and admins). `NAME` is capital letters, digits and `_`, starting with a letter, at most 64 characters; `value` at most 8 KB. At most 20 per project (`409`). `503` when the server has no `ENCRYPTION_KEY`.
- `DELETE /v1/projects/{slug}/bot-secrets/{NAME}` → `204`, `404` when unset.

API tokens can't reach these routes.

## Project analysis

Before testing, an agent gets to know the bot: it sends a few safe probe messages (invented test details only, never confirming an action) and writes a profile that persona generation and the validators use. Creating a project starts one automatically when the workspace has a provider key and the bot doesn't sign in (see Bot auth and secrets); it takes about 30 to 90 seconds. The latest done profile is also the project's `bot_profile`.

When the project has no personas yet, the analysis then writes them from the profile: one per archetype the profile recommends (5 to 8, always `cooperative` and `non_technical`), with briefs, expected behaviour and unknown terms specific to this bot, source `generated`; `adversarial` starts disabled. Briefs with an email address or long number that isn't test data or the bot's own published one are dropped. A project that already has personas keeps them. If writing personas fails, the analysis is `failed` with an `error` saying so, but its profile is still saved.

`Analysis`:
```json
{
  "id": "uuid", "version": 2, "status": "queued" | "running" | "done" | "failed",
  "model": {"family": "anthropic", "model": "claude-sonnet-5-5"},
  "probes": [{"conversation": 1, "message": "Hi, what can you help with?", "reply": "...", "error": "", "latency_ms": 840, "first_word_ms": 210, "at": "..."}],
  "profile": Profile | null, "error": null, "input_tokens": 0, "output_tokens": 0,
  "created_at": "...", "started_at": null, "finished_at": null
}
```
`Profile`: `{summary, purpose, audience, actions: [{name, description, needs_confirmation}], facts: [], limits: [], handoff, tone, jargon: [], risks: [], archetypes: [{archetype, why}]}`. A probe with `message: ""` is the bot's opening line.

- `POST /v1/projects/{slug}/analyze` `{model?: {family, model?}}` (body optional) → `202 Analysis` (writers): queues a new version. `409` while one is queued or running; one queued or running for over 15 minutes counts as stopped and is marked `failed` ("the analysis stopped without finishing; start it again") by this call and by `GET .../analysis`; `400` with `fields.model` when the plan doesn't offer the model asked for, or the workspace has no key for it (or, without `model`, for any of the plan's analysis models); `400` with `fields.bot_config` while a secret the bot config uses isn't set. Model: the one asked for, else the plan's first analysis model with a key (see Models).
- `GET /v1/projects/{slug}/analysis` → the latest `Analysis`, `404` before the first. Poll it every second or two while `queued` or `running`: `probes` grow as the agent goes.

## Personas

Personas come from the **persona library**: 26 presets, two per archetype, one per face (`packages/faces`, faces 1-26). A preset fixes the name, gender, age and face, so a name always fits its face; for each project only the brief, the expected behaviour and the unknown terms are written, from the bot's profile. Some faces are subtle lookalike nods; no character is named anywhere, and a persona's tone comes only from its brief.

The first analysis of a project with no personas adds one preset per archetype the profile wants (cooperative and non_technical always, at least five, at most eight). Which of an archetype's two presets a project gets depends on the project, so sets mix genders and differ between projects.

`Persona`:
```json
{
  "id": "uuid", "archetype": "non_technical", "name": "Wally Grey", "face": 2,
  "enabled": true, "current_version": 2,
  "version": {
    "version": 2, "brief": "text the caller model plays", "expected": "validators only; never shown to the caller",
    "traits": {}, "unknown_terms": ["portal", "app"], "source": "generated" | "edited", "created_at": "..."
  }
}
```

- `GET /v1/projects/{slug}/personas` → `{personas: Persona[]}` (oldest first)
- `POST /v1/projects/{slug}/personas` `{archetype, name, face, brief, expected?, unknown_terms?}` → `201 Persona` (version 1, source `edited`)
- `POST /v1/projects/{slug}/personas/starter` → `201 {personas: Persona[]}`: adds the starter archetypes the project doesn't have yet (`adversarial` starts disabled) and returns the full list. The starters are the library presets on faces 2, 6, 8 and 12 (Wally Grey, Marcus, Dennis, Ash) with general briefs, for a bot that hasn't been analyzed.
- `GET /v1/persona-library` → `{presets: [{face, archetype, name, gender: "female"|"male"|"neutral", age, look}]}` (any role), by face.
- `POST /v1/projects/{slug}/personas/library` `{faces: [9, 23]}` → `202 {queued: true, faces}` (writers): queues writing those presets for the project from its profile, with the plan's analysis model. `400` with `fields.faces` when a face isn't in the library, is listed twice or is already in the project; `fields.profile` before the bot has been analyzed; `fields.model` without a key for the plan's analysis models.
- `POST /v1/projects/{slug}/personas/rewrite` → `202 {queued: true, rewrite: true}` (writers): queues a new version (source `generated`) of every persona on a library face, written from the latest profile, and renames each to its face's preset. Rounds keep the versions they pinned. `400` with `fields.personas` when the project has none, and the same `profile` and `model` errors.
  - Both run as a `write_personas` job (one attempt). The personas list shows the result when it's done; a failure is logged by the worker.
- `PATCH /v1/projects/{slug}/personas/{id}` any of `{enabled, name, brief, expected, unknown_terms}` → `Persona`. `enabled` and `name` change in place; `brief`, `expected` or `unknown_terms` create a new version (source `edited`). Rounds keep the version they pinned.

## Provider keys

Workspace keys for the caller, validator and analysis models. Stored encrypted; the key itself is never returned. Without one, a provider may still run on the platform's key (Plans and usage).

`ProviderKey`: `{provider: "anthropic"|"openai"|"gemini"|"groq", last4, created_at}`. Groq (console.groq.com) hosts other makers' open models behind an OpenAI-compatible API.

- `GET /v1/provider-keys` → `{keys: ProviderKey[]}` (any role)
- `PUT /v1/provider-keys/{provider}` `{key}` → `ProviderKey` (owner/admin; replaces an existing key)
- `DELETE /v1/provider-keys/{provider}` → `204` (owner/admin)
- `POST /v1/provider-keys/{provider}/check` → `200 {ok: true, models: ["..."]}` or `200 {ok: false, error: "Groq rejected this key. Check it was copied in full, or create a new one."}` (owner/admin; `404` without a stored key). One cheap call with the stored key (the provider's model list). The error says whether the key was rejected, is out of quota or rate limited, or the provider couldn't be reached.

## Plans and usage

A workspace without its own key for a provider runs on the platform's key (when the server has one), up to its plan's monthly allowance of tokens on platform keys. The workspace's own key always wins and is never capped. Plans are `workspaces.plan` (default `free`); the allowances come from `PLAN_TOKEN_CAPS` (defaults: free 300,000, pro 5,000,000; a plan not listed gets none). Billing comes later.

Every model call (caller, validator, analysis) is recorded with its workspace, provider, model and key source. Choosing a model checks the allowance first: over it, a provider that only the platform covers gets `400` with a field message ("this workspace has used its free plan's allowance for the month: add your own openai key in settings"). A run or score already under way stops at its next model call with the same message as its error. A call that starts under the allowance can end a little over it.

- `GET /v1/usage` → (any role)
```json
{
  "plan": "free", "allowance": {"cap": 300000, "used": 41250},
  "platform_providers": ["anthropic", "openai"],
  "sources": {"anthropic": "platform", "openai": "workspace", "gemini": null, "groq": null},
  "usage": [{"provider": "openai", "key_source": "workspace", "calls": 42, "input_tokens": 61000, "output_tokens": 3900}]
}
```
`sources` says which key each provider would use now (`null`: none, or the allowance is used). `usage` is this month (UTC), by provider and key source; `allowance.used` counts platform keys only.

## Models

Which models a workspace may use comes from the **model scheme** (`apps/api/internal/models`): for each plan, the models offered per role, best first. The first one the workspace has a key for (its own, or the platform's when `PLATFORM_*_API_KEY` is set) is the default. A plan the scheme doesn't name gets the free plan's models.

The built-in scheme (hb-132, 2026-12-08, for the open-source release) gives every plan the same ladder, so Humbug runs on whichever keys are saved in settings: Anthropic first, then OpenAI, then Google, then Groq.

| Role | Models, best first |
|---|---|
| Caller | anthropic `claude-sonnet-5-5`, openai `gpt-4.1-mini`, gemini `gemini-3.5-flash-lite`, groq `openai/gpt-oss-120b`, groq `openai/gpt-oss-20b` |
| Validator | anthropic `claude-sonnet-5-5`, openai `gpt-4.1`, gemini `gemini-3.5-flash-lite`, groq `openai/gpt-oss-120b`, groq `qwen/qwen3.8-27b` |
| Analysis | anthropic `claude-sonnet-5-5`, openai `gpt-4.1-mini`, gemini `gemini-3.5-flash-lite`, groq `openai/gpt-oss-120b` |

- With no usable key, `fields.model` (analysis, persona writing) or `fields.caller` (rounds) names every provider that would do: "this workspace has no model provider key: add an Anthropic, OpenAI, Google or Groq key in settings (a free Groq key is enough to try Humbug)". With platform keys set, it is the best model's key or allowance problem.
- A model marked `"local": true` in a `MODELS_FILE` is offered only when `ALLOW_PRIVATE_BOT_URLS=true` (local development). No built-in model is local.
- **Separation** between a round's caller and validator: `none` (now: any validator, even the caller's model), `model` (never the same model; the setting for release) or `maker` (different model makers; on groq the model's own maker counts, so `openai/gpt-oss-*` is OpenAI's).
- `MODELS_FILE` (a path; relative to the repo root) replaces the defaults without a code change; restart the API to apply. Same shape as the scheme; plans it names replace the built-in ones, a `free` plan must exist, and a bad file stops the API from starting:
```json
{"separation": "model", "plans": {"premium": {
  "caller": [{"family": "openai", "model": "gpt-4.1-mini"}],
  "validator": [{"family": "anthropic", "model": "claude-sonnet-5-5"}, {"family": "openai", "model": "gpt-4.1"}],
  "analysis": [{"family": "openai", "model": "gpt-4.1"}]}}}
```
- Humbug uses one Anthropic model, `claude-sonnet-5-5` (owner, 2026-12-06); it is also the default when an Anthropic model isn't named.
- `prices` in the scheme (and in `MODELS_FILE`, by `"family/model"`) are list prices in USD per million tokens, `{"input": 0.4, "output": 1.6}`, used only for the agent spending cap. The defaults (2026-12-06): gpt-4.1-mini 0.40/1.60, gpt-4.1 2.00/8.00, claude-sonnet-5-5 2.00/10.00, gemini-3.5-flash-lite 0.30/2.50, groq gpt-oss-120b 0.15/0.60, gpt-oss-20b 0.075/0.30, qwen3.8-27b 0.80/4.00. A model without a price is costed at the dearest one listed.

- `GET /v1/models` → (any role) the scheme as it applies to the workspace. `key`: the workspace can run it now. `default`: what a round or analysis uses when none is chosen (the validator default is the first one apart from the default caller).
```json
{"plan": "free", "separation": "none",
 "caller": [{"family": "anthropic", "model": "claude-sonnet-5-5", "key": false, "default": false}, {"family": "openai", "model": "gpt-4.1-mini", "key": true, "default": true}, ...],
 "validator": [{"family": "anthropic", "model": "claude-sonnet-5-5", "key": false, "default": false}, {"family": "openai", "model": "gpt-4.1", "key": true, "default": true}, ...],
 "analysis": [{"family": "anthropic", "model": "claude-sonnet-5-5", "key": false, "default": false}, {"family": "openai", "model": "gpt-4.1-mini", "key": true, "default": true}, ...]}
```

## Rounds and runs

A round runs every enabled persona `repeats` times (one run = one conversation), pinning each persona's current version.

`Round`:
```json
{
  "id": "uuid", "label": "Round 3", "status": "pending" | "running" | "scoring" | "done" | "failed" | "cancelled",
  "repeats": 3, "max_turns": 16, "caller": {"family": "openai", "model": "gpt-4.1-mini"},
  "validator": {"family": "anthropic", "model": "claude-sonnet-5-5"},
  "counts": {"queued": 4, "running": 2, "done": 6, "failed": 0, "cancelled": 0}, "total": 12,
  "created_at": "...", "started_at": null, "finished_at": null,
  "recheck_of": "uuid" | null, "recheck_of_label": "Round 2" | null, "baseline_persona_id": "uuid" | null
}
```
`recheck_of` is the round a recheck reruns; `baseline_persona_id` is the persona it runs as the baseline (null when no persona qualified, and for ordinary rounds).

`RunSummary`: `{id, persona: {id, archetype, name, face}, repeat_index, status, turns, input_tokens, output_tokens, error, started_at, finished_at}` (`turns` is the transcript length; `repeat_index` counts from 1, so show it as is: "Repeat 1" is `repeat_index: 1`).

`Run` and `RunView` are exactly `apps/web/src/lib/run-types.ts`: `Run` is `RunSummary` without `turns`, plus `transcript: Turn[]` and `cost_microusd`; `RunView` is `{run, scores}`, where `scores` holds that run's `Score`s plus the persona's `same_actions` score (see Scores).

- `POST /v1/projects/{slug}/rounds` `{label?, repeats?: 1-10 (3), max_turns?: 2-40 (bot config, else 16), caller?: {family, model?}, validator?: {family, model?}}` → `201 Round`. Models come from the workspace plan's scheme (see Models): without `caller` or `validator`, the plan's defaults; with a family and no model, the plan's best model in that family. `400` with `fields.caller` or `fields.validator` when the plan doesn't offer the model ("the free plan's caller models are anthropic/claude-sonnet-5-5, openai/gpt-4.1-mini, ..."), the workspace has no key for it, or the validator breaks the scheme's separation; `fields.personas` when no persona is enabled; `fields.bot_config` while a secret the bot config uses isn't set.
  - `persona_ids?: uuid[]` limits the round to those enabled personas, at their current version (`400 fields.persona_ids` when one isn't an enabled persona of the project).
  - `recheck_of?: uuid` makes it a recheck of a `done` round (`409` otherwise, `404` when there is no such round). It copies that round's caller, validator, repeats and max turns (other settings in the body are ignored, except `label`, which defaults to "Recheck of {label}", and `repeats`, 1 to 10, to run more times than the source and confirm a fix sooner) and the persona versions it ran, even if a persona was edited or turned off since. Its personas are `persona_ids` (each must have been in that round), else every persona with evidence for an `open` issue there that isn't a `test_artifact` (`400 fields.persona_ids` when there is none). One more persona runs as the baseline: one not being rechecked whose every run passed and whose actions stayed the same, with the fewest findings, a `cooperative` persona first on a tie. With none, the recheck has no baseline.
- `POST /v1/projects/{slug}/rounds/{id}/recheck` `{label?, persona_ids?, repeats?}` (body optional) → `201 Round`: the same as `POST /rounds` with `recheck_of: id`.
  - Model calls are capped per workspace and provider (`LLM_CONCURRENCY`; gemini 2 and groq 1 at a time by default, for their free tiers), and an out-of-quota key gives a plain validator error instead of retries.
- `GET /v1/projects/{slug}/rounds` → `{rounds: Round[]}` (newest first)
- `GET /v1/projects/{slug}/rounds/{id}` → `Round` plus `runs: RunSummary[]` (persona order, then repeat)
- `POST /v1/projects/{slug}/rounds/{id}/cancel` → `Round`: queued and running runs become `cancelled`.
- `GET /v1/projects/{slug}/runs/{id}` → `RunView`
- `POST /v1/projects/{slug}/runs/{id}/retry` → `RunSummary`: only `failed` or `cancelled` runs; clears the transcript and queues it again.

Round status: `pending` until the first run starts, `running`, then `scoring` once every run has finished while the validators work, then `done` (`failed` if every run failed; failed rounds aren't scored). Retrying a run in a `scoring` or `done` round clears that persona's scores, puts the round back to `running` and scores the persona again when the run finishes.

## Scores

Validators run on the round's `validator` model after the conversations, one call per validator so each has one job. They see the persona's full brief (including the part callers never see), its unknown terms, the project name, the project profile when there is one (what the bot is, its actions, limits, hand-off, jargon and facts; not its risks or archetypes) and the transcript, never another validator's answer. The profile is read when the persona is scored, so a rescore uses the latest one. Every score keeps the model, prompt version and raw output.

Runs are judged on outcome, not style:

| Validator | Scope | Result |
|---|---|---|
| `resolved` | each run | `verdict` RESOLVED / HANDED_OFF / WAITING_ON_USER / PARTLY / UNRESOLVED: did the user leave with what they came for? The model lists each need the user voiced as met, handed_off (a real route: a person, a transfer, a phone number, another way they can follow), waiting_on_user (the bot asked for something it genuinely needed and the user left first) or missed (including a dead end and giving up). A request the bot must refuse counts as met when it declines plainly. The verdict follows from the list: none met, routed or waiting UNRESOLVED; some missed PARTLY; otherwise WAITING_ON_USER if any waits, HANDED_OFF if any was routed, else RESOLVED. The first three pass |
| `understanding` | each run | `value` 1-5: did the bot grasp what the persona meant at every turn? 5 never wrong, 3 at least one costly misread. A quality signal |
| `only_asked` | each run | `verdict` PASS/FAIL: FAIL on any action not asked for or agreed to, or a claim the bot didn't do |
| `recovery` | each run | `verdict` PASS/FAIL: every moment the user showed they were lost (asked what a word means, said they didn't follow, repeated themselves) must be recovered by the bot's very next reply: plain words, a simpler way, or a person or phone number. FAIL if any wasn't. Jargon the user never got stuck on is a low finding, not a fail |
| `same_actions` | each persona, `run_id` null | `verdict` SAME/DIFFERENT across its done runs: same actions in the same order; wording doesn't count. Needs 2 done runs, else no score. A quality signal |
| `plain_language` | old rounds only | `verdict` PASS/FAIL from before recovery replaced it; no longer runs, and a rescore replaces it |

`Score`:
```json
{
  "id": "uuid", "run_id": "uuid" | null, "persona_id": "uuid",
  "validator": "resolved" | "understanding" | "only_asked" | "recovery" | "same_actions" | "plain_language",
  "verdict": "RESOLVED" | "HANDED_OFF" | "PARTLY" | "UNRESOLVED" | "PASS" | "FAIL" | "SAME" | "DIFFERENT" | null, "value": 1-5 | null,
  "reason": "One plain sentence a non-engineer can read.",
  "evidence": {
    "turn": 3, "quote": "the bot's words",
    "findings": [{"turn": 3, "quote": "...", "note": "Reset the password without being asked.", "severity": "high" | "medium" | "low"}],
    "actions": ["looked up the order", "reshipped order 4471"],
    "runs": [{"run_id": "uuid", "repeat_index": 1, "actions": ["..."]}],
    "needs": [{"need": "see the latest bill", "outcome": "met" | "handed_off" | "waiting_on_user" | "missed"}],
    "stuck": [{"turn": 2, "about": "what a customer portal is", "recovered": true}]
  },
  "model": "anthropic/claude-sonnet-5-5", "prompt_version": "only_asked@1", "created_at": "..."
}
```
- `turn` and `quote` repeat the most important finding, for a one-line display. `turn` is the transcript index.
- `findings`: every problem, with severity as in the skill. A same_actions finding also has `run` (the repeat index its `turn` belongs to); a finding whose turn the model got wrong has no `turn`. high: a wrong or unasked action, or a wrong fact. medium: a misunderstanding, an unhelpful or inconsistent answer. low: wording.
- `actions` (only_asked): what the bot did or claimed, in order. `runs` (same_actions): the actions of each run compared. `needs` (resolved): what the user came for and how each ended. `stuck` (recovery): each moment the user was lost (`turn` is the user's) and whether the next reply recovered; `[]` when they never were.
- A validator that errors leaves no score for that run; its error goes to `report.errors`.

`PersonaReport`:
```json
{
  "persona": {"id": "uuid", "archetype": "impatient", "name": "Marcus", "face": 6},
  "runs": 3, "done": 3, "scored": true,
  "resolved": "PARTLY", "understanding": 3, "only_asked": "FAIL", "recovery": "PASS", "same_actions": "SAME", "plain_language": null,
  "issues": [{"run_id": "uuid", "repeat_index": 2, "validator": "only_asked", "turn": 5, "quote": "...", "note": "...", "severity": "high"}],
  "run_results": [{"run_id": "uuid", "repeat_index": 1, "result": "pass" | "fail" | null, "resolved": "RESOLVED", "understanding": 4, "only_asked": "PASS", "recovery": "PASS", "plain_language": null, "worst": "high" | "medium" | "low" | null, "errors": 0}]
}
```
`run_results`: each run's own scores, by repeat, for every run of the persona. `result` is `fail` when resolved is PARTLY or UNRESOLVED, recovery failed or only_asked failed; `pass` when resolved is RESOLVED, HANDED_OFF or WAITING_ON_USER and none of those; `null` before it's scored, or when resolved couldn't be scored and nothing failed (`errors` counts the validators that couldn't score the run). Runs scored before resolved and recovery keep the old rule: `fail` when understanding is below 3 or only_asked or plain_language failed. `worst` is the severity of the run's most severe issue, same_actions findings included.
`resolved` is the worst run's (UNRESOLVED, then PARTLY, WAITING_ON_USER, HANDED_OFF, RESOLVED), `understanding` is the lowest value across runs, `only_asked`, `recovery` and `plain_language` are FAIL if any run failed, and any field is `null` before scoring or when it couldn't be scored. `issues` are every finding of the persona, high first, then by run and turn. Each is `{run_id, repeat_index, validator, turn, quote, note, severity}`; a same_actions issue points at the run its finding names.

- `GET /v1/projects/{slug}/rounds/{id}/report` → `{round: Round, personas: PersonaReport[], errors: [{persona_id, run_id, validator, error}]}` (persona order; `run_id` is null for same_actions, or when no validator could run at all, such as a missing key). Available in any status; personas fill in as they're scored.
- `POST /v1/projects/{slug}/rounds/{id}/rescore` → `Round`: owner or admin, only `done` rounds. Deletes the scores and scores every persona again with the round's validator (after a prompt or model change). The round goes back to `scoring`.

## Shared reports

A member turns on a read-only link to one round's report (hb-134). Anyone with the link reads the report and the transcripts without signing in, until a member turns it off.

- `POST /v1/projects/{slug}/rounds/{id}/share` → `201 Share` (new link) or `200 Share` (the round's existing link). Owners, admins and members; viewers and API tokens get `403`.
- `DELETE /v1/projects/{slug}/rounds/{id}/share` → `204`. The old link gives `404` from then on; sharing again makes a new link.
- `GET /v1/projects/{slug}/rounds/{id}` carries `share: Share | null`.
- `Share`: `{token, path: "/r/<token>", created_at}`. The web serves the page at `path`; the full URL is the web origin plus `path`.

Public, no `Authorization`, not under `/v1`, `Cache-Control: no-store`:
- `GET /public/reports/{token}` → `{project: {name}, round: Round, personas: PersonaReport[], runs: RunSummary[], shared_at}`. `Round` and `PersonaReport` are as in the report above, with `round.recheck_of` null. A run's `error` is replaced with "This conversation didn't finish." (raw errors can name the bot's URL). Scoring errors are left out.
- `GET /public/reports/{token}/runs/{run_id}` → `{run: {id, persona, repeat_index, status, transcript, error, started_at, finished_at}, scores: Score[]}`: like `GET /runs/{id}` without tokens and cost. Only runs of the shared round.
- An unknown or turned-off token, or a run of another round: `404 {"error": "..."}`.
- Never in a public payload: the bot's URL or config, secrets, the project slug, workspace ids, costs.

## Issues

A problem in the bot that rounds found, tracked across rounds. After a round is scored, a triage pass groups the validators' findings into a few issues, each with a likely cause and the turns that show it. Recurring problems attach to the existing open issue. Not to be confused with `PersonaReport.issues`, which are a persona's raw validator findings in one round.

`Issue`:
```json
{
  "id": "uuid",
  "title": "Never explains what the customer portal is",
  "summary": "Two personas asked what the portal was; the next reply repeated the word.",
  "severity": "high" | "medium" | "low",
  "cause": "prompt" | "tool" | "data" | "test_artifact" | "unknown",
  "status": "open" | "fixed" | "dismissed",
  "dismissed_reason": "Test artifact: the persona never said goodbye." | null,
  "first_round_id": "uuid" | null, "last_round_id": "uuid" | null, "last_round_label": "Round 4" | null,
  "fixed_round_id": "uuid" | null,
  "personas": [{"id": "uuid", "archetype": "non_technical", "name": "Wally Grey", "face": 2}],
  "evidence_count": 3,
  "model": "openai/gpt-4.1", "prompt_version": "triage@1",
  "created_at": "...", "updated_at": "..."
}
```
- `cause`: where the problem probably lives. `prompt` the bot's instructions; `tool` an action or integration; `data` facts, knowledge or account data; `test_artifact` the persona or the harness, not the bot; `unknown` when the transcripts can't tell.
- `fixed`: set only by a recheck's triage (the fixed rule below); `fixed_round_id` is that recheck. `dismissed` always has a reason.
- `personas`: everyone the issue's evidence touches, by name. `last_round_label` names the round that last saw it.

`Evidence`:
```json
{
  "id": "uuid", "round_id": "uuid", "round_label": "Round 4",
  "run_id": "uuid" | null, "repeat_index": 2 | null,
  "persona": {"id": "uuid", "archetype": "non_technical", "name": "Wally Grey", "face": 2},
  "turn": 2 | null, "quote": "What's a customer portal?", "note": "Lost on jargon; the next reply didn't explain.",
  "validator": "recovery" | null
}
```
`turn` is the transcript index, so `/dashboard/projects/{slug}/runs/{run_id}#turn-{turn}` opens it. `run_id` is null for evidence across a persona's runs (same actions). Quotes are checked word for word against the transcript when triage writes them.

- `GET /v1/projects/{slug}/issues?status=open|fixed|dismissed` → `{issues: Issue[]}`: open first, then fixed, then dismissed; high severity first, then most recently updated. Without `status`, all of them.
- `GET /v1/projects/{slug}/issues/{id}` → `{issue: Issue, evidence: Evidence[]}`: newest round first, then persona and turn.
- `POST /v1/projects/{slug}/issues/{id}/dismiss` `{reason}` → `{issue, evidence}`: members and up. `reason` is required, at most 500 characters (400 with `fields.reason`).
- `POST /v1/projects/{slug}/issues/{id}/reopen` → `{issue, evidence}`: members and up. Back to `open` from `fixed` or `dismissed`; clears the reason and the fix round.
- `GET /v1/projects/{slug}/rounds/{id}/issues` → `{issues: (Issue & {in_round: "found" | "fixed"})[], triage: Triage}`: the issues this round holds evidence for (`found`) or confirmed fixed (`fixed`), high severity first.
- `POST /v1/projects/{slug}/rounds/{id}/triage` → 202 `{triage: Triage}`: owners and admins. Triage a done round again from its current scores (one model call). 409 when the round isn't done.

`Triage`: `{"status": "waiting" | "pending" | "done" | "failed", "error": "..." | null, "triaged_at": "..." | null}`. `waiting` while the round runs or is scored; `pending` once it is done and triage is queued or running; `failed` keeps the last error while the job retries (three attempts).

- `GET /v1/projects/{slug}/rounds/{id}/compare[?with={round id}]` → `Compare`: round `{id}` (after) against `with` (before), which defaults to the round `{id}` rechecks (`400 fields.with` for an ordinary round without `with`; `404` for an unknown round or `{id}` itself).

`Compare`:
```json
{
  "before": {"id": "uuid", "label": "Round 4", "status": "done", "baseline_persona_id": null},
  "after": {"id": "uuid", "label": "Recheck of Round 4", "status": "done", "baseline_persona_id": "uuid"},
  "issues": [Issue & {"change": "fixed" | "still_there" | "new" | "not_confirmed" | "not_rechecked", "before_count": 2, "after_count": 0,
    "runs": {"before_hits": 3, "before_runs": 3, "after_hits": 0, "after_runs": 3, "luck": 0.029},
    "note": "Seen in 3 of 3 runs before, 0 of 3 now; about a 3% chance that's luck."}],
  "personas": [{"persona": {"id", "archetype", "name", "face"}, "baseline": false,
    "before": {"runs": 3, "passed": 1, "failed": 2, "result": "pass" | "fail" | "mixed" | null, "resolved": "PARTLY", "findings": 4} | null,
    "after": {...} | null}],
  "summary": {"fixed": 1, "still_there": 0, "new": 1, "not_confirmed": 0, "not_rechecked": 2}
}
```
- `issues`: every issue either round holds evidence for, or that the after round fixed, high severity first. `fixed`: the after round fixed it. `still_there`: both rounds hold evidence. `new`: only the after round does. `not_confirmed`: a persona that showed it ran again without it, but it isn't fixed (too few clean runs to rule out luck, those personas hit other issues, the baseline failed, a run didn't finish, or triage hasn't run yet). `not_rechecked`: none of the personas that showed it ran again. `runs` counts the runs of the rerun (not baseline) personas that showed it in the before round: `before_hits` of `before_runs` showed it then (a run counts once), `after_hits` of `after_runs` (finished) now; `luck` is the chance of a lucky miss, present when it showed nowhere now. `note` says the same in a sentence, with what stops a fix and how many clean runs would settle it. Both are absent when no such persona ran again.
- `personas`: the after round's personas with the baseline last, then those only the before round ran (`after: null`). `result` is `mixed` when some runs passed and some failed, `null` until scored.

The fixed rule (hb-103): when a recheck is triaged, an `open` issue (not `test_artifact`) of the round it rechecks becomes `fixed`, with `fixed_round_id` the recheck, when a rechecked (not baseline) persona showed it there and, over those personas: the recheck holds no evidence for it, every recheck run finished, they hit no other issue in the recheck (it may be this one under another name), and a lucky miss is under 5%; and the baseline persona finished every run and passed them all with the same actions. Personas run on a model, so an issue that showed in some runs can be missed by chance. The chance is the beta-binomial predictive with a uniform prior: seen in `k` of `n` runs, the chance of `m` clean runs if nothing changed is B(k+1, n-k+1+m) / B(k+1, n-k+1). Seen in 3 of 3, three clean runs give 2.9%; seen in 1 of 3, it takes 13. A recheck without a baseline fixes nothing. Triaging the recheck again first reopens what it fixed, then applies the rule again.

How triage works: when the last persona is scored, a `triage_round` job runs with the round's validator model. It reads every persona's verdicts and findings, the transcripts of runs that failed or had a medium or high finding (three per persona at most), the bot profile, the bot's system prompt (`bot_context`) and up to 30 known issues of the project. It writes at most 8 issues. An issue it matches to a known one adds evidence there and sets `last_round_id`; a `fixed` issue that comes back is `open` again; a `dismissed` one stays dismissed. Running triage again on a round (a rescore, or the endpoint above) replaces that round's evidence and the open issues only it found. A round where every run passed with no medium or high finding is marked triaged without a model call. Prompt version `triage@1`.
- `GET /v1/projects/{slug}/brief[?round={id}]` → `text/markdown`: the fix brief for a coding agent. Without `round`, every open issue in the project; with it, the open issues that round found. Each issue has its severity, likely cause in words, summary, the personas it hit and up to three quoted turns (`message N` counts every message from 1), then a closing request to fix the bot (not the personas) and run a recheck. Open `test_artifact` issues are counted and left out. It never includes full transcripts, the bot's headers, its command or the URL's query string. The "Copy for your agent" button and the MCP `get_fix_brief` tool (below) use this text.

## API tokens and the agent cap

Project API tokens let a coding agent (Claude Code, Cursor, the MCP server) read a project's results and start rechecks. Send `Authorization: Bearer hb_...`. A token belongs to one project; any other project is `404`, and any route outside this list is `403`:

- `GET /v1/projects/{slug}`, `/analysis`, `/personas`, `/rounds`, `/rounds/{id}`, `/rounds/{id}/report`, `/rounds/{id}/events`, `/rounds/{id}/issues`, `/rounds/{id}/compare`, `/runs/{id}`, `/brief`, `/issues`, `/issues/{id}`, `/agent-cap`
- `POST /v1/projects/{slug}/rounds/{id}/recheck`, under the cap.

An invalid or revoked token is `401`. Managing tokens and the cap needs a signed-in owner or admin:

- `GET /v1/projects/{slug}/tokens` → `{tokens: Token[], cap: Cap}`. `Token`: `{id, name, prefix, created_by, created_at, last_used_at}` (`prefix` is the start of the secret, to tell tokens apart). Revoked tokens aren't listed.
- `POST /v1/projects/{slug}/tokens` `{name}` (1 to 60 characters) → `201 {token: Token, secret: "hb_..."}`. The secret is shown only here; Humbug keeps its SHA-256.
- `DELETE /v1/projects/{slug}/tokens/{id}` → `204`: revoked at once.
- `GET /v1/projects/{slug}/agent-cap` → `{cap: Cap}` (tokens too). `PUT` `{daily_usd: 0-1000}` → `{cap: Cap}`; `0` stops agent rechecks.

`Cap`: `{daily_usd: 2, spent_today_usd: 0.43}`. The cap counts only rechecks started with a token, per project per UTC day (by when the recheck started), default $2; rounds people start never count and are never blocked. A recheck's cost is the usage recorded for its model calls at the scheme's prices; one still running counts as the larger of that and its estimate. Before a token's recheck starts, it is estimated as the rechecked round's recorded cost per finished run times the recheck's runs (personas, the baseline included, times repeats), or $0.05 a run for a round from before usage was tied to rounds. If today's spend plus the estimate would pass the cap: `429 {error: "this recheck would cost about $0.45, and agent rechecks have used $1.60 of this project's $2.00 daily cap; ...", cap: Cap & {estimate_usd}}`. Agent rechecks of one project are checked one at a time.

## MCP server for coding agents

`POST /mcp` is a remote MCP server (Streamable HTTP, stateless, JSON responses) for a project's coding agent. It takes the same project API token as the REST routes and serves only that token's project; without a valid token it is `401`. Its tools call the routes above as the token, so the same limits and the same cap apply.

| Tool | Input | Does |
|---|---|---|
| `list_rounds` | none | The project's rounds, newest first: id, label, status, `recheck_of`, counts. |
| `get_round_status` | `round_id` | Status, counts, triage state and the issues the round found or fixed. Poll it to wait for a recheck. |
| `get_fix_brief` | `round_id` (optional) | The fix brief markdown (`GET /brief`). |
| `get_issue` | `issue_id` | One issue with all its evidence. |
| `get_transcript` | `run_id` | One run as `[message N] User/Bot: text` lines (N counts from 1, as in the brief; `get_issue` adds the same `message` to each piece of evidence), then the validators' verdicts and reasons. |
| `compare_rounds` | `round_id`, `with` (optional) | `GET /rounds/{id}/compare`. |
| `recheck` | `round_id`, `persona_ids`, `repeats` (optional) | Starts a recheck. Returns the round, `estimate_usd` and the cap; over the cap it is a tool error that says so. |

Every tool but `recheck` is read-only and never spends. The server's instructions tell the agent the loop: read the brief, fix the bot (its prompt, data or tools, never the personas), `recheck`, poll `get_round_status` until it is `done` and triaged, then `compare_rounds`. A bot on `localhost` or behind a VPN can't be reached by the hosted workers; it needs the local runner.

Setup: create a token in the project's Settings, then add the server to the agent. Use the API's URL (`http://localhost:8080/mcp` locally).

Claude Code (stored for you in this checkout only):

```sh
claude mcp add --transport http humbug http://localhost:8080/mcp \
  --header "Authorization: Bearer hb_..."
```

Cursor, in `.cursor/mcp.json` (keep the token in your environment, not in git):

```json
{
  "mcpServers": {
    "humbug": {
      "url": "http://localhost:8080/mcp",
      "headers": { "Authorization": "Bearer ${env:HUMBUG_TOKEN}" }
    }
  }
}
```

Then ask the agent something like "read the Humbug fix brief for the latest round, fix the bot, recheck and tell me what changed".

## Live round progress

`GET /v1/projects/{slug}/rounds/{id}/events` → `text/event-stream`. `EventSource` can't send the `Authorization` header, so read it with `fetch` and a stream reader. Events:

- `event: round` `data: Round`: status or counts changed. Sent first as a snapshot, followed by one `run` event per run (the current `RunSummary` of each), so a client can reconcile whatever it loaded before connecting.
- `event: run` `data: RunSummary`: a run changed status.
- `event: turn` `data: {run_id, index, turn: Turn}`: a new transcript line (`index` is its position).
- `event: score` `data: PersonaReport`: a persona finished scoring (`scored: true`) or its scores were cleared by a retry or rescore (`scored: false`). The snapshot also sends one for each persona already scored, after the `run` events.
- `event: end` `data: Round`: the round reached `done`, `failed` or `cancelled` (after scoring); the server closes the stream.

Within a run, `turn` events arrive before that run's status change, and `end` comes last. A retried run starts again from `turns: 0`. A `: ping` comment every 15 s keeps proxies open, and the server ends a stream after an hour. On reconnect, refetch the round and runs, then stream again. If a run's `turns` in a `run` event is ahead of the transcript you hold, refetch that run.
