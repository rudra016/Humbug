<p align="center">
  <img src="apps/web/src/app/icon.svg" width="72" height="72" alt="Humbug logo: a striped humbug sweet" />
</p>

<h1 align="center">Humbug</h1>

<p align="center">
  <b>Find out who your chatbot leaves behind.</b><br />
  Simulated customers talk to your chatbot or LLM agent several times each. See who left helped, who got stuck, and what it did that nobody asked for.
</p>

<p align="center">
  <a href="https://humbug.rudrakumar.in">humbug.rudrakumar.in</a> ·
  <a href="skills/persona-testing">The skill</a> ·
  <a href="docs/api.md">API</a>
</p>

## What it does

Unit tests and scripted flows check that a bot gives the right answer to the line you expected. Real people don't say that line. They ramble, answer "nah, I've looked" instead of "no", change their mind halfway, or don't know what "verification code" means. And an LLM bot that handled a conversation once may handle it differently the next time.

Humbug tests for that:

1. **Analyses your bot.** A few safe probe messages, plus anything you paste (system prompt, docs), become a profile: what the bot is for, what it can do, its limits and its jargon.
2. **Writes personas from the profile.** Each persona has a face, a name and a brief: a 78-year-old who doesn't know what a portal is, someone impatient who wants a person, someone who changes their mind. You can edit or turn them off.
3. **Runs a round.** Each persona talks to your bot several times, as separate conversations.
4. **Scores every conversation.** A run passes when the user got what they came for (or a proper hand-off), the bot got them unstuck whenever they were lost, and it did nothing they didn't ask for. Understanding and taking the same actions every run are scored too. Every verdict links to the turn where it went wrong.
5. **Helps you fix it.** Issues are grouped across runs, a fix brief can go to your coding agent (over MCP or copy and paste), and a recheck reruns the personas that failed, with a before and after comparison.

Rounds update live while they run, and a round's report can be shared as a read-only link.

## Use it

- **Hosted:** [humbug.rudrakumar.in](https://humbug.rudrakumar.in), free while in early access. Add a model key in Settings and point a project at your bot.
- **As a skill, without the platform:** [`skills/persona-testing`](skills/persona-testing) is the same method as an Agent Skill for Claude Code, Codex, Cursor, Gemini CLI and other agents, on any model provider. Your agent writes the personas, runs the conversations and reports the scores.

  ```sh
  npx degit rudra016/Humbug/skills/persona-testing persona-testing
  ```

- **Self-hosted:** see [Run it locally](#run-it-locally) and [Deploy](#deploy).

## Bots it can test

- An **HTTP endpoint**: you say where the message goes in the request and where the reply is in the response (Humbug guesses common shapes, and "Test connection" shows what it found).
- An **OpenAI-style chat completions API**.
- Bots that **stream** their answer as server-sent events, with time to first word recorded.
- **WebSocket** bots, one connection per conversation.
- Bots behind an **API key or a login** (token or cookie session), with secrets stored encrypted.

Voice bots aren't supported yet. Details: [docs/api.md](docs/api.md).

## Models

Humbug runs on the model keys a workspace saves in Settings, best first: Anthropic (Claude Sonnet 5.5), then OpenAI (gpt-4.1-mini plays the personas and analyses, gpt-4.1 scores), then Google (Gemini Flash Lite), then Groq (gpt-oss-120b). A free Groq key is enough to try it; an OpenAI or Anthropic key gives the best results. A round of three personas, three runs each, costs well under a dollar on gpt-4.1-mini, scoring included.

## Run it locally

Needs Node 22+, Go 1.27+ and Docker.

1. `cp .env.example .env` and fill in:
   - `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY` and `CLERK_SECRET_KEY` from a [Clerk](https://dashboard.clerk.com) application with **Organizations** enabled (they are Humbug's workspaces);
   - `ENCRYPTION_KEY` (`openssl rand -base64 32`);
   - `GROQ_API_KEY` for the demo bots.

   The local Postgres needs no setup; `DATABASE_URL` in the template points at it.
2. Start everything:

   ```sh
   make setup      # npm install, and links .env into apps/web
   make dev        # Postgres :54320, migrations, API :8080, worker, web :3000, demo bots :9999 (logs in .logs/)
   make dev-status # what is running
   make check      # Go vet, build and tests; web typecheck and lint
   ```

3. Open http://localhost:3000, sign up, add a model key in Settings and create a project.

### Demo bots

`make dev` also starts `apps/demobot` on `127.0.0.1:9999`. Local addresses need `ALLOW_PRIVATE_BOT_URLS=true` in `.env` (never on a server).

| Bot | Endpoint | Project config |
|---|---|---|
| Kettle Co, an appliance store's support bot | `POST /chat`, plain text | `{"type": "http", "url": "http://127.0.0.1:9999/chat"}` |
| Kettle Co, streamed | `POST /chat/stream`, server-sent events | `{"type": "http", "url": "http://127.0.0.1:9999/chat/stream"}` |
| Kettle Co over a WebSocket | `GET /chat/ws` | `{"type": "websocket", "url": "ws://127.0.0.1:9999/chat/ws"}` |
| BuyBuyBaby, a shop assistant behind a login | `POST /chat/ecommerce` | see below |

BuyBuyBaby tests bots behind a login. `POST /auth/login` with `{"client_id": "buybuybaby-humbug", "client_secret": "bbb-dev-secret"}` returns a bearer token (also set as the `bbb_session` cookie) that expires after 5 minutes, so a round crosses an expiry. The chat answers `401` without a valid token, and replies `{"reply": "...", "handoff": false}` from one test customer's three orders. `DEMOBOT_SHOP_CLIENT_ID`, `DEMOBOT_SHOP_CLIENT_SECRET` and `DEMOBOT_TOKEN_TTL` (such as `30s`) change it. These are throwaway dev credentials.

### One conversation from the command line

`humbug converse` plays one persona against a bot and prints the transcript. Keys come from the environment only (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` or `GROQ_API_KEY`); it never reads `.env`.

```sh
go run ./apps/runner/cmd/humbug converse --persona p1.md --bot bot.json --about "Kettle Co's support chat" --out run.json
```

`p1.md` is a persona brief in the skill's format (only the part above the `---` line reaches the model playing the persona), and `bot.json` is a bot config as in [docs/api.md](docs/api.md). `--help` lists every flag.

## Deploy

The hosted version runs on Vercel (web), Render (API and worker) and Neon (Postgres).

- **Database:** a [Neon](https://console.neon.tech) project. The **pooled** connection string is `DATABASE_URL`, the **direct** one (host without `-pooler`) is `DATABASE_URL_UNPOOLED`.
- **Web:** Vercel, root directory `apps/web`. Set the Clerk keys, `NEXT_PUBLIC_API_URL` (the API's public URL, built into the pages, so set it before the first build) and `NEXT_PUBLIC_SITE_URL` (the site's own URL, for metadata and share images).
- **API and worker:** one Render web service from `apps/api/Dockerfile` (build context the repo root; leave Render's root directory empty), Docker command `/app/all`: it applies migrations, then serves the API and runs the worker in one process. Health check `/healthz`. Env: `DATABASE_URL`, `DATABASE_URL_UNPOOLED`, `CLERK_SECRET_KEY`, `ENCRYPTION_KEY` (new for production), `WEB_ORIGIN` (the web URLs, comma-separated), `ALLOW_PRIVATE_BOT_URLS=false`. Render sets `PORT`. To split them later: `/app/api` with a pre-deploy `/app/migrate`, and a background worker running `/app/worker`.
- **Clerk webhooks** (optional; keep names and memberships in sync after sign-up): an endpoint at `<API URL>/webhooks/clerk` for `user.*`, `organization.*` and `organizationMembership.*`, with its signing secret in `CLERK_WEBHOOK_SIGNING_SECRET`.

## Repository

| Path | What |
|---|---|
| `apps/web` | Next.js app and landing page |
| `apps/api` | Go API, background jobs (River), migrations and SQL |
| `apps/runner` | `humbug` CLI |
| `apps/demobot` | Demo bots for local testing |
| `packages/core` | Go shared by the API and the CLI: bot adapters, conversations, analysis, scoring |
| `packages/faces` | The hand-drawn persona faces |
| `skills/persona-testing` | The method as a standalone Agent Skill |
| `docs/api.md` | API, bot config and MCP reference |

Go is one module at the root (`github.com/rudra016/humbug`). This repo is built with coding agents working side by side; [AGENTS.md](AGENTS.md) has the house rules.
