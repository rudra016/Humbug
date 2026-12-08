# AGENTS.md: how to work in the Humbug repo

Read this before you do anything. It applies to every coding agent here: **Claude Code** (`@claude`) and **Cursor** (`@cursor`). The owner is `@rudra`. Product context lives in `plan.md` (locked decisions, UI direction, schema, roadmap; kept on the owner's machine only, gitignored, so update it in place but never commit it); setup lives in `README.md`.

Two agents work **in the same checkout at the same time**. Most rules below exist so you don't break each other's work.

## 1. Dev servers: Claude Code owns them

| Service | Port | Log |
|---|---|---|
| Web (Next.js, hot reload) | 3000 | `.logs/web.log` |
| API (Go) | 8080 | `.logs/api.log` |
| Worker (Go, River) | none | `.logs/worker.log` |
| Postgres (Docker) | 54320 | `docker compose logs postgres` |
| Task board (`make board`) | 6420 | for the owner, not agents |

- **Claude Code** starts the stack with `make dev` at the start of a session (when `make dev-status` shows it stopped) and stops it with `make dev-down`.
- **Everyone else, including Cursor: assume the stack is already running.** Never run `make dev`, `make dev-down`, `make api|worker|web`, `npm run dev`, `next dev`, `go run ./cmd/api`, `go run ./cmd/worker` or `docker compose up/down`. Never start anything on another port (no 3001, no 8081). A second server means two copies of the app and confusing results.
- To look: `make dev-status` (processes plus health checks), `make dev-logs s=api` (or `web`, `worker`), or read `.logs/*.log` directly.
- The web app hot-reloads. **The Go API and worker do not.** After changing Go code in `apps/api`, run `make dev-restart s=api` (or `s=worker`). It restarts the same process on the same port. It is the one lifecycle command any agent may run. Add a line to your task notes when you do it.
- If a service is down or unhealthy and one restart doesn't fix it, don't improvise. Set your task to **Blocked**, paste the relevant log lines into its notes, and tell the owner.

## 2. Tasks: Backlog.md

Tasks are markdown files in `backlog/tasks/` (ids `hb-1`, `hb-2`, …). **`backlog/` is local only**: it is gitignored, never committed and never pushed. Use the pinned CLI: `npx backlog …` (never install it globally). Add `--plain` for agent-readable output. `npx backlog <command> --help` lists every option.

- **Statuses:** `To Do` → `In Progress` → `Done`, plus `Blocked`.
- **Labels are areas:** `web`, `api`, `db`, `worker`, `runner`, `faces`, `infra`, `docs`.
- **Types:** `feature`, `bug`, `task`, `chore`, `enhancement`, `docs`, `spike`. **Priority:** `High`, `Medium`, `Low`.

### The loop

1. **One task at a time.** Never have more than one task `In Progress` under your name.
2. **Pick in this order:**
   1. Your own `In Progress` task (resume it).
   2. `bug` tasks assigned to you, `High` first.
   3. Other tasks assigned to you, `High` first.
   4. An unassigned `To Do` task, **only if the owner told you to pick freely**.

   Never take a task assigned to the other agent.
   ```sh
   npx backlog task list --plain -a @cursor --exclude-status Done
   npx backlog task list --plain -s "In Progress"        # what everyone is on
   ```
3. **Collision check before claiming.** Look at every `In Progress` task. If another agent's task shares an area label with yours, pick a different task or ask the owner. **`db` is exclusive**: only one task in the whole repo may change migrations or SQL queries at a time.
4. **Claim before you write code:**
   ```sh
   npx backlog task edit hb-12 -s "In Progress" -a @cursor
   ```
5. **Stay in scope.** Do only what the task and its acceptance criteria say. Log progress with `--append-notes "…"`. If the scope turns out wrong, write that in the notes and ask the owner rather than growing the task.
6. **Found a bug outside your task?** Don't fix it inline. File it, then carry on:
   ```sh
   npx backlog task create "Bug: <what is broken>" --type bug --priority High -l api \
     -d "Steps to reproduce / expected / actual / log excerpt" -a @claude
   ```
   - **Assign the bug to the agent who owns that code**: the one whose `Done` task last touched it (check `git log` and task notes).
   - If that's unclear, leave it unassigned and tell the owner.
   - If the bug blocks your task, set yours to `Blocked` with the note `blocked by hb-N`.
   - Bugs assigned to you come before your feature work (step 2).
7. **Finish:**
   1. Run the checks in section 4.
   2. Tick the acceptance criteria (`--check-ac 1 --check-ac 2`) and Definition of Done items (`--check-dod 1`).
   3. Write `--final-summary "what changed, how it was verified"`.
   4. Set `-s Done`.
   5. Commit (section 3).

   Then go back to step 2.

## 3. Git: shared working tree

- **Never** run `git add -A`, `git add .`, `git commit -a`, `git stash`, `git reset`, `git checkout -- <file>`, `git restore`, `git clean`, a rebase or a branch switch. All of these touch the other agent's uncommitted work.
- Commit **only the files you changed for your task**. Start the message with the task id. Never commit anything under `backlog/` (it's gitignored; don't force-add it).
  ```sh
  git add apps/api/internal/httpapi/projects.go
  git commit -m "hb-12: projects API (create, list)"
  ```
- Don't reformat or tidy files outside your task.
- **Never push** unless the owner asks.

## 4. Checks before marking Done

| You touched | Run |
|---|---|
| Anything | `make check` (Go vet, build and tests; web typecheck and lint; safe while servers run) |
| Go API or worker | `make dev-restart s=api` or `s=worker`, then hit the endpoint (`curl localhost:8080/...`) |
| SQL queries | `make sqlc`, then `make check` |
| Migrations | `make migrate`, then `make check` |
| Web pages | Load the page on :3000 and confirm it renders with no errors in `.logs/web.log` |

`npm run build:web` is fine while dev runs (dev builds into `.next/dev`). Only run it when the task needs a production-build check.

## 5. Secrets and config

- **Never read, print or commit** `.env` or `apps/web/.env.local` (a symlink to `.env`). To check that a variable is set without showing it: `grep -c '^CLERK_SECRET_KEY=.' .env`.
- A new variable goes into `.env.example` (with a comment) and `apps/api/internal/config` (Go) or `process.env` (web). Then ask the owner to fill in `.env`.
- **Never run `clerk init`.** The project already uses Clerk app `app_3N3GuJzdroHp2sTfiuE6chxQDfs`; `init` can create a second app and overwrite the keys.

## 6. Stack conventions

**Next.js 16** (`apps/web`). This is newer than most training data.
- Read `node_modules/next/dist/docs/` before writing Next code (see `apps/web/AGENTS.md`).
- Middleware is `src/proxy.ts`.
- Cache Components is on: anything that reads auth or the request (`<Show>`, `auth()`, `<SignIn>`) goes inside `<Suspense>`, or the build fails.

**Clerk v7 (Core 3).**
- Use `<Show when="signed-in">`. `<SignedIn>` and `<SignedOut>` are gone, and `createRouteMatcher` is deprecated.
- Server code calls the Go API through `src/lib/api.ts` (`apiGet`), which forwards the session token.

**Go API** (`apps/api`): chi, pgx, River, goose and sqlc.
- Go is **one module** at the repo root (`github.com/rudra016/humbug`). There is no `go.work`. Code shared by the API and the runner goes in `packages/core/...`; `apps/api/internal` cannot be imported by the runner.
- SQL lives in `internal/store/queries/*.sql`. Run `make sqlc` after changing it, and never hand-edit the generated `internal/store/*.go`.
- Migrations:
  - New file `internal/db/migrations/NNNNN_name.sql` with `-- +goose Up` and `-- +goose Down`.
  - **Never edit a migration that has been applied**; add a new one instead.
- Jobs live in `internal/jobs`. Workers use `DATABASE_URL_UNPOOLED`.

**UI.**
- Follow `plan.md` section 3a. Use the tokens in `apps/web/src/app/globals.css` (`bg-paper`, `bg-card`, `text-ink`, `text-ink-2`, `border-line`, `bg-accent`, `text-pass`, `text-fail`, `rounded-control`, `rounded-card`).
- No new colours, gradients, glows or icon-in-a-circle decorations.
- Mono font only for literal machine values (ids, slugs, URLs, config, CLI). No uppercase or mono eyebrow labels, and let spacing separate things rather than dividers. Details: `plan.md` section 3a, items 4 to 6 and 11.
- Persona faces: `prototypes/persona-faces.html` is the source of truth. **Do not redesign them or add detail.**

**Naming.** The product is "Humbug" in prose and `humbug` in code, the CLI and packages.

## 7. Handy commands

```sh
make help                      # every make target
make dev-status                # is the stack up?
make dev-logs s=api            # recent API log
make check                     # all checks
npx backlog task list --plain --exclude-status Done
npx backlog task hb-12 --plain # read one task
npx backlog search "faces" --plain
```
