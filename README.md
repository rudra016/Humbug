# Humbug

Test chatbots and LLM agents with simulated users. See `plan.md` for the product plan.

## Just the skill

Prefer to run the method inside your own coding agent? [`skills/persona-testing`](skills/persona-testing) is Humbug's persona testing as an Agent Skill. It works in Claude Code, Codex, Cursor, Gemini CLI and other agents, on any model provider. Its README covers installing it (`npx degit rudra016/Humbug/skills/persona-testing persona-testing`) and running it.

## Run it locally

Needs Node 22+, Go 1.27+ and Docker.

```sh
make setup      # npm install, and links .env into apps/web
make dev        # Postgres :54320, migrations, API :8080, worker, web :3000, demo bots :9999 (background, logs in .logs/)
make dev-status # what is running
make check      # all checks
make board      # task board on :6420
```

## Try one conversation (CLI)

`humbug converse` plays one persona against your bot and prints the transcript. It needs a caller key in the environment (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY` or `GEMINI_API_KEY`); it never reads `.env`.

```sh
export ANTHROPIC_API_KEY=...
go run ./apps/runner/cmd/humbug converse --persona p1.md --bot bot.json --about "Kettle Co's support chat" --out run.json
```

- `p1.md` is a brief in the PERSONAS.md format from the persona-testing skill. Only the part above the `---` line reaches the caller model.
- `bot.json` is the skill's bot config (`references/adapter-config.md`), or `{"type": "chat_completions", "url": "...", "model": "..."}` for an OpenAI-compatible bot.

Run `go run ./apps/runner/cmd/humbug converse --help` for every flag.

## Demo bots

`make dev` also starts `apps/demobot` on `127.0.0.1:9999` (it needs `GROQ_API_KEY` in `.env`). Point a project at one of them to try Humbug end to end. Private addresses like this need `ALLOW_PRIVATE_BOT_URLS=true` in `.env` (never on a server).

- **Kettle Co**, `POST /chat`: an appliance store's support bot, open to anyone. It takes `{message, history, session}` and answers in plain text, so the project needs only `{"type": "http", "url": "http://127.0.0.1:9999/chat"}`.
- **Kettle Co, streamed**, `POST /chat/stream`: the same bot answering as server-sent events (`{"delta": "..."}` chunks, then `[DONE]`), relayed from the model as it writes, for testing streaming bots. The project needs only `{"type": "http", "url": "http://127.0.0.1:9999/chat/stream"}`.
- **BuyBuyBaby**, `POST /chat/ecommerce`: a baby-gear shop's assistant behind a login, for testing auth-backed bots. The login belongs to one test customer, Jordan Lee, with three orders (one shipped, one delayed, one returned and refunded), and the bot answers from them.
  - `POST /auth/login` `{"client_id": "buybuybaby-humbug", "client_secret": "bbb-dev-secret"}` returns `{access_token, token_type: "Bearer", expires_in: 300}` and sets the same token as the `bbb_session` cookie.
  - `/chat/ecommerce` takes the token as `Authorization: Bearer ...` or the cookie, and answers `401` with `{"error": "unauthorized" | "invalid_token" | "token_expired"}` otherwise. Tokens expire after 5 minutes, so a round crosses an expiry.
  - It replies `{"reply": "...", "handoff": false}`; `handoff` is true when it passes the customer to a person.
  - Change the credentials or lifetime with `DEMOBOT_SHOP_CLIENT_ID`, `DEMOBOT_SHOP_CLIENT_SECRET` and `DEMOBOT_TOKEN_TTL` (for example `30s` to see expiry quickly). These are throwaway dev credentials.

## Working with agents

Claude Code and Cursor share this checkout. `AGENTS.md` has the rules: Claude Code owns the dev servers, there is one Backlog.md task per agent at a time, bugs get filed as tasks, and commits contain only the agent's own files. Tasks live in `backlog/tasks/`, which is kept on this machine only (gitignored); use `npx backlog task list` or `make board`.

All configuration lives in the repo-root `.env` (template: `.env.example`).
`apps/web/.env.local` is a symlink to it.

## Accounts to set up

**Clerk** (dashboard.clerk.com)
1. Application: `app_3N3GuJzdroHp2sTfiuE6chxQDfs` (Next.js). The project already uses Clerk, so **never run `clerk init`**, which can create a second app and overwrite the keys. To restore keys: `npx -y clerk@latest auth login`, then `link --app <id>` and `env pull`. Copy the Development keys into `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY` and `CLERK_SECRET_KEY`.
2. Enable **Organizations** (they are our workspaces). Turning on "membership required" is recommended, so every user works inside a workspace.
3. Optional: under Organizations → Roles, add custom roles `org:owner` and `org:viewer`. Clerk's built-in `org:admin` and `org:member` map to admin and member. Unknown roles fall back to viewer.
4. Optional: enable GitHub as a social connection.
5. Webhooks (needed for updates and deletes; first sign-in works without them): add an endpoint at `<public API URL>/webhooks/clerk`, subscribe to `user.*`, `organization.*` and `organizationMembership.*`, and put the signing secret in `CLERK_WEBHOOK_SIGNING_SECRET`. Locally this needs a tunnel to `:8080`.

**Neon** (console.neon.tech)
1. Create a project. Under Connect, copy the **pooled** string into `DATABASE_URL` and the **direct** string (host without `-pooler`) into `DATABASE_URL_UNPOOLED`.
2. Run `make migrate`.

## Deploy

- **Web**: Vercel, root directory `apps/web`. Set the Clerk keys and `NEXT_PUBLIC_API_URL` (the API's public URL; it is built into the pages, so set it before the first build).
- **API and worker**: Render, from one image (`apps/api/Dockerfile`, build context the repo root; leave Render's root directory empty).
  - One web service runs everything: Docker command `/app/all` applies migrations, then serves the API and runs the worker in one process. Health check path `/healthz`. A free instance sleeps after about 15 minutes without requests, and the worker sleeps with it.
  - To split them later: a web service with `/app/api` and pre-deploy `/app/migrate`, and a background worker with `/app/worker`.
  - Env: `DATABASE_URL` (Neon pooled), `DATABASE_URL_UNPOOLED` (Neon direct; migrations and the worker need it), `CLERK_SECRET_KEY`, `ENCRYPTION_KEY` (new for production, the same on every service), `WEB_ORIGIN` (the Vercel URL), `ALLOW_PRIVATE_BOT_URLS=false`, provider keys if the server should have its own. Render sets `PORT`; leave `API_ADDR` unset.

## Layout

`apps/web` Next.js · `apps/api` Go API, workers, migrations · `apps/runner` CLI and local runner · `packages/core` Go code shared by the API and runner · `skills/persona-testing` the method as a standalone Agent Skill · `prototypes/` locked face designs. Go is one module at the root: `github.com/rudra016/humbug`.
