# Humbug

Test chatbots and LLM agents with simulated users. See `plan.md` for the product plan.

## Run it locally

Needs Node 22+, Go 1.27+ and Docker.

```sh
make setup      # npm install, and links .env into apps/web
make dev        # Postgres :54320, migrations, API :8080, worker, web :3000 (background, logs in .logs/)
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

- **Web**: Vercel, root directory `apps/web`. Set the Clerk keys and `NEXT_PUBLIC_API_URL`.
- **API and worker**: Railway, or Azure Container Apps. Both use one image (`docker build -f apps/api/Dockerfile .` from the repo root). API start command `/app/api`, worker `/app/worker`, pre-deploy `/app/migrate`. The worker must use `DATABASE_URL_UNPOOLED`.

## Layout

`apps/web` Next.js · `apps/api` Go API, workers, migrations · `apps/runner` CLI and local runner · `packages/core` Go code shared by the API and runner · `prototypes/` locked face designs. Go is one module at the root: `github.com/rudra016/humbug`.
