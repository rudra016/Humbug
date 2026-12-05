# Humbug API (v1)

The contract between the Go API (`apps/api`) and the web app (`apps/web`). The API owner (`@claude`) keeps this file current; change it in the same commit as the endpoint. Endpoints marked *(hb-N)* are not built yet: code against the shape, use fixtures until the task is Done.

## Basics

- Base URL `NEXT_PUBLIC_API_URL` (local `http://localhost:8080`). Every `/v1` route needs `Authorization: Bearer <Clerk session token>`. Server code uses `apiGet` / `apiPost` in `apps/web/src/lib/api.ts`; browser code (only for streaming) gets the token from Clerk's `getToken()`.
- Everything is scoped to the caller's **active workspace** (Clerk organization). No active workspace → `409 {"error": "no active workspace: ..."}`.
- Roles: `owner`, `admin`, `member` can write; `viewer` gets `403` on writes. Provider keys need `owner` or `admin`.
- Errors: `{"error": "sentence"}`, and for validation `400 {"error": "...", "fields": {"field": "problem"}}`.
- Times are RFC 3339 UTC strings. Ids are UUIDs except users and workspaces (Clerk ids).

## Me

`GET /v1/me` → `{user_id, workspace_id, role}`

## Projects

`Project`: `{id, name, slug, bot_config, bot_context, bot_profile, created_by, created_at, updated_at}`

- `GET /v1/projects` → `{projects: Project[]}`
- `POST /v1/projects` `{name, bot_config, bot_context?}` → `201 Project`. `bot_config` follows `packages/core/bot` (the skill's bot.json, or `{"type": "http"|"chat_completions", "url": ...}`).
- `GET /v1/projects/{slug}` → `Project`
- `POST /v1/projects/{slug}/check` `{message?}` → `200 CheckResult` (writers). `CheckResult`: `{ok, problem?, steps: [{event: "start"|"say"|"end", status, latency_ms, reply, ended?, notes?, error?, raw?}]}`. A failing bot is `ok: false` with `problem`, still `200`.

## Personas

The four faces that exist are the four starter archetypes: `non_technical` (face 2), `impatient` (6), `vague_reference` (8), `adversarial` (12).

`Persona`:
```json
{
  "id": "uuid", "archetype": "non_technical", "name": "Walter", "face": 2,
  "enabled": true, "current_version": 2,
  "version": {
    "version": 2, "brief": "text the caller model plays", "expected": "validators only; never shown to the caller",
    "traits": {}, "unknown_terms": ["portal", "app"], "source": "generated" | "edited", "created_at": "..."
  }
}
```

- `GET /v1/projects/{slug}/personas` → `{personas: Persona[]}` (oldest first)
- `POST /v1/projects/{slug}/personas` `{archetype, name, face, brief, expected?, unknown_terms?}` → `201 Persona` (version 1, source `edited`)
- `POST /v1/projects/{slug}/personas/starter` → `201 {personas: Persona[]}`: adds the starter archetypes the project doesn't have yet (`adversarial` starts disabled) and returns the full list.
- `PATCH /v1/projects/{slug}/personas/{id}` any of `{enabled, name, brief, expected, unknown_terms}` → `Persona`. `enabled` and `name` change in place; `brief`, `expected` or `unknown_terms` create a new version (source `edited`). Rounds keep the version they pinned.

## Provider keys

Workspace keys for the caller and validator models. Stored encrypted; the key itself is never returned.

`ProviderKey`: `{provider: "anthropic"|"openai"|"gemini", last4, created_at}`

- `GET /v1/provider-keys` → `{keys: ProviderKey[]}` (any role)
- `PUT /v1/provider-keys/{provider}` `{key}` → `ProviderKey` (owner/admin; replaces an existing key)
- `DELETE /v1/provider-keys/{provider}` → `204` (owner/admin)

## Rounds and runs

A round runs every enabled persona `repeats` times (one run = one conversation), pinning each persona's current version.

`Round`:
```json
{
  "id": "uuid", "label": "Round 3", "status": "pending" | "running" | "done" | "failed" | "cancelled",
  "repeats": 3, "max_turns": 16, "caller": {"family": "openai", "model": "gpt-4.1-mini"},
  "counts": {"queued": 4, "running": 2, "done": 6, "failed": 0, "cancelled": 0}, "total": 12,
  "created_at": "...", "started_at": null, "finished_at": null
}
```
`RunSummary`: `{id, persona: {id, archetype, name, face}, repeat_index, status, turns, input_tokens, output_tokens, error, started_at, finished_at}` (`turns` is the transcript length).

`Run` and `RunView` are exactly `apps/web/src/lib/run-types.ts`: `Run` is `RunSummary` without `turns`, plus `transcript: Turn[]` and `cost_microusd`; `RunView` is `{run, scores}` (scores stay `[]` until week 4).

- `POST /v1/projects/{slug}/rounds` `{label?, repeats?: 1-10 (3), max_turns?: 2-40 (bot config, else 16), caller: {family, model?}}` → `201 Round`. `400` with `fields.caller` when the workspace has no key for that family, `fields.personas` when no persona is enabled. Default models: anthropic `claude-opus-5-5`, openai `gpt-4.1-mini`; gemini needs `model`.
- `GET /v1/projects/{slug}/rounds` → `{rounds: Round[]}` (newest first)
- `GET /v1/projects/{slug}/rounds/{id}` → `Round` plus `runs: RunSummary[]` (persona order, then repeat)
- `POST /v1/projects/{slug}/rounds/{id}/cancel` → `Round`: queued and running runs become `cancelled`.
- `GET /v1/projects/{slug}/runs/{id}` → `RunView`
- `POST /v1/projects/{slug}/runs/{id}/retry` → `RunSummary`: only `failed` or `cancelled` runs; clears the transcript and queues it again.

Round status: `pending` until the first run starts, `running`, then `done` when every run has finished (`failed` if every run failed). Week 4 adds `scoring` between `running` and `done`.

## Live round progress

`GET /v1/projects/{slug}/rounds/{id}/events` → `text/event-stream`. `EventSource` can't send the `Authorization` header, so read it with `fetch` and a stream reader. Events:

- `event: round` `data: Round`: status or counts changed. Sent first as a snapshot, followed by one `run` event per run (the current `RunSummary` of each), so a client can reconcile whatever it loaded before connecting.
- `event: run` `data: RunSummary`: a run changed status.
- `event: turn` `data: {run_id, index, turn: Turn}`: a new transcript line (`index` is its position).
- `event: end` `data: Round`: the round finished; the server closes the stream.

Within a run, `turn` events arrive before that run's status change, and `end` comes last. A retried run starts again from `turns: 0`. A `: ping` comment every 15 s keeps proxies open, and the server ends a stream after an hour. On reconnect, refetch the round and runs, then stream again. If a run's `turns` in a `run` event is ahead of the transcript you hold, refetch that run.
