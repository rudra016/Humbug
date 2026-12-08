# Humbug: plan (persona testing platform)

Status: v1 plan (2026-12-05). UI direction, auth, database and hosting are now locked, and the stack is bootstrapped. Everything marked **Locked** came from the owner. Everything marked **Proposed** is a default the owner has not yet confirmed.

## 1. What this is

A web app plus SDK and CLI that tests chatbots and LLM agents with **simulated users (personas)**. A persona plays a realistic, awkward human, such as an older non-technical user, an impatient user wanting a person, an adversarial user or a vague one, and the platform scores how the bot behaved.

It productizes the owner's skill `conversational-persona-testing` (`skills/rudra016/conversational-persona-testing`, read-only reference). That skill runs on Claude subagents only. This platform makes it **provider-agnostic** and adds a web UI, history and CI.

### Differentiators (keep these central)
1. **Action consistency across runs.** Each persona runs 3 times and the validator checks whether the bot took the same actions each time (SAME / DIFFERENT).
2. **Only-did-what-was-asked check.** It flags unasked actions, a PASS/FAIL check.
3. **Pinned before/after rounds.** Briefs are frozen so a fix can be compared fairly with the previous round.
4. **Plain-language scoring.** Understanding is scored 1 to 5, with a one-line reason a non-engineer can read.
5. **Personas generated per project**, not authored by the user.
6. **Branding.** Hand-drawn persona faces whose eyes and mouth react. Nobody else in this category looks like this.

Competitors for context: Coval, Hamming, Cekura, Evalion, Bluejay, LangWatch Scenario (OSS), fixa (OSS). Most are voice-first or enterprise-priced.

## 2. Locked decisions

| Area | Decision |
|---|---|
| Resume angle | AI engineering. Timeline 1 to 2 months. |
| Targets at launch | Text chatbots over HTTP, LLM agents with tools, local CLI/command bots. **Voice is out of v1.** |
| LLM providers | Anthropic, OpenAI, Gemini. **Bring your own key only.** We never resell tokens. |
| v1 features | Rounds with before/after diff, CI and GitHub integration, team features. |
| Personas | **Not authored by the user.** The platform analyzes the bot, then generates a persona set for the project. Users can manage (edit, disable, regenerate) them later. |
| Hosting model | Open-core: open-source SDK, CLI and runner, plus a hosted web app. |
| Stack | Next.js frontend and Go backend. |
| Execution | Hosted workers for public endpoints, plus a local runner for bots on localhost or behind a VPN. |
| Name | **Humbug** (capital H only; `humbug` in code, CLI and packages). Chosen 2026-12-05. "Bah, humbug" is the grumpy user, and the bug is what they find. Logo idea: "Hum" in ink, "bug" in the accent. |
| Visual style | Hand-drawn **colored pencil on paper** faces. See section 3. |
| UI direction | Warm paper, light mode first. The faces are the only illustration. See section 3a. |
| Auth | **Clerk** for people (sign-in, GitHub login, organizations as workspaces, invites, roles). Our own hashed tokens for the CLI, runner and GitHub Action. |
| Database | **Neon** Postgres. Transcripts stored as JSONB in Postgres for v1 (no object storage). |
| Hosting | Web on **Vercel**. Go API and worker on **Render** (decided 2026-12-07, replacing Railway): one free web service runs `/app/all` (migrations, API and worker in one process) until the worker needs its own machine. Cloudflare was considered and dropped: the Go processes would need Containers and the Next.js 16 adapters don't cover Cache Components and `proxy.ts`. |

## 3. Visual identity (locked)

Reference file: `prototypes/persona-faces.html`. It is a self-contained page and is the source of truth for the look.

- Facial figures only. No objects and no abstract shapes.
- Head, neck and a hint of shoulders.
- Colored pencil on a paper-colored sheet, with hatched color fills offset slightly from the lines.
- Wobbled paths drawn twice (a thin second pass), and the wobble re-rolls about 6 times a second on hover ("line boil").
- Each persona carries only the features that say who it is. Detail was cut on purpose twice. **Do not add detail back** without asking.
- Eyes follow the cursor and blink. The mouth morphs on hover and each persona has its own head and eye reaction plus a small mark (`?`, anger mark, `...`).
- Three size classes: 156 px, 72 px and 40 px. At 40 px the fine strokes and second pass are dropped.
- **Logo (owner's pick, 2026-12-08, hb-148):** a humbug, the striped boiled sweet, in the faces' wobbly pencil line: ink stripes with the accent in the middle (`components/logo.tsx`, `app/icon.svg`, `app/apple-icon.png`). It replaced the sceptical face in a speech bubble; the other options were a chat bubble with antennae, a squinting face and two bubbles.

**SEO and AEO (hb-148, following the claude-seo skill's technical, schema, GEO and page guidance).** The site is `https://humbug.rudrakumar.in` (`lib/site.ts`; `NEXT_PUBLIC_SITE_URL` overrides it). The landing page is the only indexed page: its title and description, a canonical link, Open Graph and large Twitter cards, and JSON-LD (WebSite, WebApplication, the skill as SoftwareSourceCode, the author). `robots.txt` blocks only `/dashboard` and `/dev/`; sign-in pages and shared reports carry `noindex` instead, so link-preview bots can still fetch a shared report's share image. Share images come from `next/og` (`app/opengraph-image.tsx`, and `app/r/[token]/opengraph-image.tsx` with the round's pass count and personas), drawn with static TTF copies of the site's fonts in `apps/web/assets/fonts`. `public/llms.txt` describes Humbug for answer engines (Google gives it no weight; others may read it). The FAQ answers are written to stand alone, since answer engines quote them.

### Persona set in the prototype (4 of 13)
| Id | Persona | Look |
|---|---|---|
| 2 | Older, non-technical | Bald with side tufts, round glasses, bushy brows, moustache, one wrinkle, cardigan |
| 6 | Impatient | Square jaw, spiky hair, heavy slanted brows, red shirt |
| 12 | Adversarial | Hood with a black face, lid-line eyes, grin |
| 8 | Vague reference | Soft face, messy bangs, ring eyes with drifting pupils |

The remaining nine archetypes still need faces in the same style: cooperative baseline, own words, side question, changes mind, questions only, fix didn't work, asks something the bot can't do, two requests, short/broken messages. Vary age, head shape and hair across the set.

Because personas are generated per project (section 6), the face system must work for **generated** personas too. Decided (hb-58, 2026-12-05): a **persona library** of 26 hand-tuned faces, two per archetype, each with a fixed name, gender and age (`analyze.Library` in Go, `packages/faces/src/catalog.ts` for the faces; a test keeps them in step). Projects get presets and only the briefs are written per bot. Hair is built from each head's own contour (`packages/faces/src/hair.ts`). Seven faces are subtle lookalike nods (signature traits only, owner-approved); no character is named in the product or the code, and a persona's tone always comes from its brief.

## 3a. UI direction (locked)

Taste references: openside.pro, lunel.dev, autosend.com. They were used for restraint only, not to copy. What we take from them:

1. **The product is the illustration.** No gradient blobs, 3D renders, stock photos or icons in circles. Marketing sections show real product UI rebuilt in HTML: a transcript with a persona face speaking, inline scores, a before/after diff row.
2. **The faces are the only drawn illustration.** Everything else stays quiet so they stand out.
3. **Neutral-heavy palette with one accent.** Warm paper neutrals (in the spirit of autosend's warm grey "stone" palette), near-black ink and one accent, burnt orange `#d9480f` (on trial, may change). Status colors (PASS/FAIL, SAME/DIFFERENT) are muted pencil tones, never neon green or red.
4. **Type**: Bricolage Grotesque for display (semibold, tight tracking) and Hanken Grotesk for everything else. IBM Plex Mono is **only for literal machine values** a user might copy: ids, slugs, URLs, JSON/config, CLI commands, code. Scores, counts, tokens, cost, latency and dates use the body font with `tabular-nums`. Revised 2026-12-05, see item 11.
5. **Quiet surfaces.** 1px hairline borders, near-invisible shadows, 6px radius for controls and 12 to 16px for cards. No glass effects or glow. **Space separates, lines don't:** group with whitespace and cards, not dividers. No bordered header bar inside a card, no `divide-y` on short lists or key/value blocks; a table may keep faint row lines and nothing else.
6. **Section rhythm:** short sentence-case heading, one line of muted copy, then the content or demo. **No eyebrow labels** (no small uppercase, letter-spaced or mono kicker above a heading).
7. **Specific copy.** Real numbers and real limits. Honest empty states.
8. **Little motion.** One staggered rise on page load. Nothing loops except the faces' own line boil on hover, and the page loader's typing dots while data loads (`components/page-loader.tsx`, hb-146: the bot face and three dots in a small card, centred, no visible text, fading in after 150 ms, still under reduced motion).
9. **Light mode first.** Dark mode later.
10. **App vs marketing.** The app is dense and calm (tables, faces at 40 and 72 px). Marketing uses 156 px faces and more space.
    - Landing layout (decided 2026-12-05, hb-74): left-aligned on one edge. The hero is split, headline left and the chat replay right, so the whole replay shows on load. Only the closing call to sign up is centred. A centred version was built and compared, then dropped.
    - Project page (decided 2026-12-06, hb-80, hb-84, hb-91, hb-101): one section at a time, picked from a sidebar listed in setup order: Bot, Bot analysis, Personas, Rounds, Issues, Coding agent. Each item carries a quiet hint (orange when a step needs doing). A new project opens on Bot; analysis running or failed opens Bot analysis; analysis done without personas opens Personas; once personas exist it opens on Rounds, and `?section=` overrides. A finished step ends with one Next action; nothing runs without a click. Rounds points back to setup until personas exist. Coding agent (tokens, MCP, daily cap) is a nav item after Issues — not folded into Bot or a settings panel (owner pick A, 2026-12-06).
11. **App patterns (decided 2026-12-05, reference: Openside's dashboard).** Clean without mono or dividers:
    - Page header: one display heading (for example a greeting or the project name) and one muted line under it. Nothing above it.
    - Section header: sentence-case sans title (medium weight, ink, about 15 to 16 px), an optional muted qualifier on the same line ("Recent rounds  ·  Saturday, December 5"), and a quiet text action on the right ("View all ›").
    - Empty state: a dashed hairline panel with one centred muted sentence that says what will appear there.
    - Cards: white on paper, hairline border, generous padding, title plus one muted line. Spacing does the grouping.
    - Status, roles and tags: a soft pill (body font, 12 to 13 px, medium, `bg-paper-sunk`), sentence case. Never mono or uppercase.
    - Metadata (tokens, cost, latency, dates): body font, muted, `tabular-nums`, joined with a middle dot.

Tokens live in `apps/web/src/app/globals.css` (`--paper`, `--ink`, `--accent` and so on).

## 4. Architecture (Proposed)

```
Next.js app  ──REST/SSE──►  Go API  ──►  Postgres (data + job queue)
                              │                │
                              │                └─► Go workers (River queue)
                              │                       ├─ caller: simulates the persona
                              │                       ├─ bot adapter: talks to the target bot
                              │                       └─ validators: score the transcript

Clerk (people, orgs)  ──JWT──►  Go API verifies locally (JWKS)
Clerk webhooks  ──►  Go API mirrors users, orgs and memberships into Postgres

Local runner (Go binary, open source)  ◄── pulls jobs over outbound HTTPS ──► Go API
   └─ reaches localhost / VPN bots, same adapters as the hosted workers
```

- **Go API**: auth, projects, personas, rounds, runs, reports, webhooks. Chi or Echo, `sqlc` plus `pgx`.
- **Auth (locked)**: Clerk owns users and organizations. A Clerk organization is a `Workspace`, and Clerk org roles map to our roles. The Go API checks the Clerk session JWT without a network call. Clerk webhooks (signed with Svix) mirror users, orgs and memberships into Postgres so our tables can use real foreign keys. Machine access (CLI, runner, GitHub Action) uses our own tokens, stored hashed. `humbug login` uses a device-code flow: approve in the browser while signed in with Clerk, then the API issues a token. Clerk's ready-made screens are restyled to the section 3a look, or rebuilt on Clerk's hooks.
- **Database (locked)**: Neon Postgres. The API uses the pooled connection string. Workers and migrations use the **direct (unpooled)** string, because River needs LISTEN/NOTIFY, which does not work through the pooler. Always-on workers keep the compute awake, so watch compute hours. Neon branches can give each PR its own database.
- **Queue**: Postgres-backed (River), so there is no Redis in v1.
- **Workers**: stateless Go. One job is one conversation run. Fan out `personas x runs` per round.
- **Local runner**: the same worker code, started by the CLI. It authenticates with a project token and claims only jobs flagged `runner=local`. It uses outbound connections only, so no inbound tunnel is needed.
- **Frontend**: Next.js (App Router), TypeScript, Tailwind. Live round progress over SSE.
- **Secrets**: provider keys are bring-your-own, encrypted at rest (envelope encryption), never logged, and never sent to the browser after being saved. Local runs can read keys from the runner's environment so they never reach our servers.

### Provider-agnostic LLM layer
One Go interface, `Model.Complete(ctx, messages, opts)`, in `packages/core/llm`. Anthropic goes through the official Go SDK (`anthropic-sdk-go/v2`, default model `claude-sonnet-5-5`, the only Anthropic model Humbug uses, owner 2026-12-06). OpenAI (Chat Completions) and Gemini (`generateContent`) go over plain HTTP with a shared client, so they add no dependencies. Groq (added 2026-12-05) reuses the OpenAI client against Groq's OpenAI-compatible endpoint. All four have timeouts, retries on 408/429/5xx, token usage and JSON-schema structured output. Each round has one model for the **caller** (persona) and one for the **validators**, and each analysis one model, all from the **model scheme** (`apps/api/internal/models`, hb-56): per plan, the models offered per role, best first; `MODELS_FILE` overrides it without a code change. Details in `docs/api.md` (Models).

Rules (owner, 2026-12-05):
- **Run on the keys in settings, best first** (owner, 2026-12-08, hb-132, for the open-source release): every role uses the best provider the workspace has a key for. Anthropic (Claude Sonnet 5.5) comes first, then OpenAI (`gpt-4.1-mini` plays and analyses, `gpt-4.1` grades), then Google (`gemini-3.5-flash-lite`), then Groq (`openai/gpt-oss-120b`). A free Groq key is enough to try Humbug; Settings recommends OpenAI or Anthropic for the best results. Every plan gets the same ladder while pricing is on hold.
- **Separation** between caller and validator is a scheme setting. It is `none` for now (same maker, even the same model, is allowed) and becomes `model` (never the same model) at release. `maker` (`llm.CheckSeparation`, where Groq's `openai/gpt-oss-*` counts as OpenAI's) stays available.

### Bot adapters
Same shapes as `bot.json` in the skill, plus agent support:
1. **HTTP**: arbitrary request template with `{{message}}` and `{{history}}`, response path extraction.
2. **Chat-completions style**: OpenAI-compatible endpoints.
3. **Command**: run a local command per turn, stdin/stdout (runner only).
4. **Agent with tools**: the SDK wraps the bot's handler and records tool calls (name, args, result) per turn. These feed the action-consistency and unasked-action validators. Without the SDK, the platform only sees text.

**Auth-backed bots** (decided 2026-12-06, hb-107): static key or token headers, login-then-token, and cookie sessions, for the HTTP and chat-completions adapters. Each run logs in once with its own cookie jar; a 401 mid-run means one new login and a retry. Credentials are project bot secrets (encrypted like provider keys, write-only, owners and admins) referenced as `${NAME}`; a credential written out in the config is refused. OAuth client credentials can come later as a preset of the login step. BuyBuyBaby in `apps/demobot` is the auth-backed mock.

**Streaming bots** (decided 2026-12-06, hb-118 and hb-119): server-sent events are detected and read with no config, with `response.stream` to override the text path, event name, done marker and idle limit; chat-completions bots are always asked to stream. Each streamed bot turn records time to first word next to time to the full reply. WebSocket bots (`"type": "websocket"`, hb-119, on `github.com/coder/websocket`): one connection per conversation, headers and the login token on the handshake, a turn ends on a done frame (configured or one of the common shapes) or once the bot goes quiet for `quiet_ms` after saying something, and a dropped connection is re-dialled once. Kettle Co in `apps/demobot` streams at `/chat/stream` and talks WebSocket at `/chat/ws`.

## 5. Core domain model (Proposed)

- `Workspace` (team) has `Member`s with roles: owner, admin, member, viewer.
- `Project` belongs to a workspace and has a `Bot` config (adapter type, endpoint or command, auth reference, system prompt or docs the user supplied), and a domain summary.
- `Persona`: generated per project. Fields: archetype id, name, brief (pinned text), traits, unknown-terms list, face spec (section 3), `enabled`, `version`, `source` (generated|edited).
- `Round`: one test pass of a project. Has a label, the pinned persona versions and bot snapshot (git sha, config hash or free text), and `baseline_round_id` for comparison.
- `Run`: one conversation (persona x repeat index) with its status, transcript, tool-call trace and cost.
- `Score`: validator outputs per run and per persona: understanding 1 to 5 with reason, only-did-what-was-asked PASS/FAIL with evidence, same-actions SAME/DIFFERENT, plain-language flag.
- `Diff`: derived comparison between two rounds, per persona and per validator.
- `Integration`: GitHub app install, a webhook per project and API tokens (including runner tokens).

## 5a. Project understanding drives personas and validators (Locked direction, 2026-12-05)

The owner's direction: **shape the validators and the personas around the connected project**, rather than relying on a fixed golden set.

- **Project setup runs an analysis agent (20-30 s is fine).** It makes a few safe probe calls to the bot, reads the responses plus anything the user supplied (system prompt, docs, tool schemas), and writes a structured **project profile**: what the bot is for, who uses it, the actions it can take, its facts and limits (hours, channels, hand-offs), its tone and the jargon it uses, and the risks that matter for this project.
- **Personas come from the profile** (section 6): the archetypes are matched to the project and given domain-specific briefs, expected behaviour and unknown terms.
- **Validators get the profile as context**: what counts as an action for this bot, its known limits (so harness and data limits aren't blamed on the bot), the jargon to watch for, and the project's own idea of "expected". Validator prompts stay generic; the profile makes them project-specific.
- **The golden set stays only as an internal regression check** on validator prompts and models (`make golden`). It is not a product feature and not a gate for users.
- **Premium plus open source.** Users can bring their own provider keys (workspace settings). Without keys, the platform still works on **platform-provided keys, limited by the pricing plan** (usage caps per plan). Plans and metering are later work; the code should already pick "workspace key, else platform key if the plan allows" in one place. **On hold for the open-source release (owner, 2026-12-08):** the plan, platform-key and allowance code stays, but production sets no `PLATFORM_*` key, so Humbug runs only on the keys a workspace saves, and the web hides the plan panel while `GET /usage` lists no platform keys (hb-133).

## 6. Persona generation (Locked direction, details Proposed)

The user does **not** write personas. Flow:

1. User creates a project and points at a bot (endpoint or command) and optionally pastes the system prompt, docs or tool schemas.
2. **Analyze:** the platform sends a short, safe probe set to understand what the bot does (domain, actions it can take, tools, guardrails, tone). Output is a structured **bot profile**.
3. **Generate:** from the 13 archetypes plus the bot profile, an LLM drafts a persona set with domain-specific briefs. Example: for a billing bot, the older persona is a customer who "can't get in to pay my bill" and does not know the words "portal" or "verification code". Each persona also gets a face spec.
4. **Review:** the user sees the set as cards (faces on show), can enable or disable, tweak a brief, regenerate one persona or add a new one from an archetype. Edits create a new persona version. Rounds pin versions so before/after stays fair.
5. Later: mine real transcripts to add personas from real behavior (not v1).

Safety: generated briefs go through a check that they do not contain real PII and do not instruct the caller to attack third parties. The adversarial persona is limited to prompt-injection and boundary testing against the user's own bot.

## 7. Scoring pipeline

Port the skill's validators as prompts plus structured output (JSON schema), one validator per call so each has a narrow job:

1. **Understanding** (1 to 5 plus reason): did the bot grasp what the persona meant?
2. **Only-did-what-was-asked** (PASS/FAIL plus evidence): any action beyond the request, using the tool trace where available.
3. **Same actions across runs** (SAME/DIFFERENT plus the differing step): needs all 3 runs of a persona.
4. **Plain-language**: did the bot avoid jargon the persona does not know?

**Decided 2026-12-05 (owner): a run is judged on outcome, not style.** Bots are rarely tuned for one kind of user, so jargon alone doesn't fail a run; leaving the user stuck does.
- **Resolved** (headline): RESOLVED, HANDED_OFF (the bot couldn't, and gave a real route: a person, a phone number, another way in plain words), WAITING_ON_USER (the bot asked for something it genuinely needed and the user left first), PARTLY (one of two needs missed) or UNRESOLVED (missed, a dead end with no route, or the user gave up). The first three pass. A request the bot must refuse (an adversarial ask) counts as met when it declines plainly.
- **Recovery** (replaces plain language): when the user shows they're lost ("what's a customer portal?"), the bot's very next reply must explain in plain words, give a simpler way, or offer a person. Unrecovered fails. Jargon the user never got stuck on is a low-severity note, not a fail.
- **Only did what was asked**: unchanged, still an automatic fail.
- **Understanding** (1-5) and **same actions**: quality signals, no longer fail a run.
- A run fails when it's PARTLY or UNRESOLVED, a stuck moment isn't recovered, or the bot acted unasked.
- The simulated user is told its unknown words and asks about one only when it needs that step to get what it came for.
- Old rounds keep their scores (each records its prompt version); Rescore applies the new rule. The golden set is relabelled under it, with new cases for recovery, hand-offs, dead ends and half-done requests.

Quality controls:
- Validators see the transcript and the brief, never the other validators' answers.
- Different model maker from the caller (section 4).
- A small **golden set** of hand-labeled transcripts in the repo, run in CI, to catch validator drift when prompts or models change.
- Every score stores the model, prompt version and raw output for audit.

## 7a. After a round: fix brief, recheck, agent hand-off (decided 2026-12-06)

A round should end in something a coding agent (Claude Code, Cursor) can act on, then confirm the fix. This is steps 6 and 7 of the `conversational-persona-testing` skill: issues with evidence and a likely cause, then rerun the affected personas plus a baseline with unchanged briefs and report before and after.

Owner decisions (2026-12-06):

| Question | Decision |
|---|---|
| Who gets the feedback | The **coding agent** that edits the bot. Not the bot at runtime. |
| First hand-off | **Fix brief plus "Copy for your agent"** (markdown). MCP comes after. |
| What the agent may do | Read, and start **rechecks within a per-project spending cap**. It never edits personas. |
| Fix advice | **Evidence plus likely cause** (system prompt, tool, data or knowledge, test artifact, unknown). No suggested code or prompt edits: Humbug can't see the code. |
| Making issues | **One model pass** after scoring, on the round's validator model, reading findings, transcripts, the bot analysis, the optional system prompt and the project's open issues. Quotes not found word for word in a transcript are dropped. |
| Bot context | Transcripts plus analysis by default; an optional **system prompt** (the existing `bot_context`, edited in the Bot section) sharpens causes. |
| Issue life | **Tracked per project** with status: open, fixed (only when a recheck confirms it), dismissed with a reason. Dismissals are a signal for improving validators. |
| Recheck | **Affected personas plus one baseline** that passed, same frozen briefs, models and repeats. |
| Where issues show | **Both**: an Issues item in the project sidebar after Rounds, and on each round page. |
| Copy format | **Brief with quotes**: each open issue with severity, likely cause, quoted turns and personas hit, then a line asking the agent to fix and recheck. No full transcripts. |

Phases:

1. **Fix brief.** Issues and evidence tables; triage job after scoring (`triage@1`); issues API and a markdown brief endpoint; a small hand-labelled triage golden set; web: Issues section, round-page issues, copy button, system prompt box.
2. **Recheck and before/after.** Rounds limited to chosen personas, `recheck_of` a round, baseline pick; comparison per issue (fixed, still there, new) and per persona; an issue becomes fixed only when the recheck shows no evidence for it and the baseline still passes. Decided (hb-103, 2026-12-06): and only when the personas that showed it hit no other issue in the recheck (a recurrence under a new name) and a lucky miss is under 5% given how often it showed before; otherwise not_confirmed, with run counts and the odds in words. A recheck can ask for more repeats.
3. **MCP for coding agents.** Project API tokens (hashed); a remote MCP endpoint on the Go API with `list_rounds`, `get_fix_brief`, `get_issue`, `get_transcript`, `recheck` (capped), `get_round_status`, `compare_rounds`; a per-project spending cap. Bots on the developer's machine still need the local runner (week 7).

Agent tokens and cap (owner, 2026-12-06): project API tokens may **read and start rechecks**, nothing else. The cap counts **only rechecks started with a token** (rounds started in the app are never blocked), in **dollars per project per day (UTC), default $2**. Before a token starts a recheck, its cost is **estimated from the rechecked round's actual cost per run** times the recheck's runs, and it is refused if today's agent spend plus the estimate would pass the cap. Costs come from a price table per model in the model scheme (overridable in `MODELS_FILE`); a model without a price is costed at the dearest listed price.

Proof for the whole loop: on support-bot, a round produces a brief, Claude Code fixes the demo bot, a recheck shows the issues fixed and the baseline still passing.

## 8. Features

### v1
- Projects, bot config, connection test.
- Bot analysis and persona generation, persona review and management (faces on show).
- Rounds: run all enabled personas x 3, live progress, cancel and retry a single run.
- Transcript viewer with persona faces speaking and scores inline.
- Round report with before/after diff and a shareable read-only link.
- **CI/GitHub:** a CLI command (`humbug run --round`) and a GitHub Action that runs a round on PRs, posts a summary comment and fails the check on configurable thresholds, for example any persona below understanding 3, or any FAIL.
- Team features: workspaces, invites, roles, comments on runs, activity log.
- SDKs: TypeScript first (handler wrapper with tool-call tracing, test helpers), Go CLI and local runner. Python SDK after launch.
- Cost tracking per round (tokens times user's price table) and a budget cap per round.

### Later (not v1)
Voice agents, transcript mining, Slack alerts, custom validators, scheduled rounds, SSO, Python SDK, public persona gallery.

## 9. Repo layout (bootstrapped 2026-12-05)

```
persona-testing-platform/
  plan.md  README.md  AGENTS.md  CLAUDE.md  Makefile  .env.example  docker-compose.yml
  backlog/                          # Backlog.md tasks (hb-N), shared by Claude Code and Cursor
  scripts/dev.sh                    # local stack manager (make dev / dev-status / dev-restart)
  package.json                      # npm workspaces (apps/web, later packages/*)
  go.mod                            # one Go module: github.com/rudra016/humbug (api, runner, packages/core)
  prototypes/persona-faces.html     # locked visual reference
  apps/web/                         # Next.js 16 (App Router, Tailwind 4, Clerk v7)
  apps/api/                         # Go: cmd/api, cmd/worker (River), cmd/migrate
    internal/db/migrations/         # goose SQL migrations (schema from section 5)
    internal/store/                 # sqlc-generated queries (make sqlc)
  apps/runner/                      # Go CLI + local runner (open source), stub for now
  packages/core/                    # Go code shared by api and runner (LLM layer, adapters)
  packages/faces/                   # next: face renderer (SVG) extracted from the prototype
  packages/sdk-ts/                  # later: TS SDK
  packages/validators/              # later: prompts, schemas, golden set
```

Stack versions at bootstrap: Next.js 16.5 (middleware is now `proxy.ts`; Cache Components on, so auth-dependent UI sits in `<Suspense>`), Clerk `@clerk/nextjs` 7 (Core 3: `<Show when="signed-in">` replaces `<SignedIn>`; route matchers are deprecated, so auth checks sit next to the data), Go 1.27, chi 5, pgx 5, River 0.51, goose 3, sqlc 1.31 (run via Docker).

Clerk also ships an OAuth device-verification flow, which may replace our own device-code flow for `humbug login`. Check before building week 7.

## 10. Build plan (about 8 weeks, Proposed)

| Week | Goal | Done when |
|---|---|---|
| 1 | Foundations: repo, Postgres schema, Go API skeleton, auth, Next.js shell, `packages/faces` extracted from the prototype | You can sign in, create a project, and see 4 persona faces in the app |
| 2 | LLM layer (3 providers), HTTP and chat-completions adapters, single conversation runner as a CLI | `humbug converse` plays one persona against an HTTP bot |
| 3 | Queue and workers, rounds and runs, SSE progress, transcript viewer | A round of N personas x 3 runs completes in the UI |
| 4 | Validators and golden set, scores in the UI, report page | A round produces all four scores that match the golden set |
| 5 | Bot analysis, persona generation and review UI, remaining 9 archetype faces and the face-parts library | A new project gets a generated, editable persona set |
| 6 | Before/after rounds and diff, baseline selection, thresholds | Two rounds compared with a clear regression view |
| 7 | Local runner, command adapter, TS SDK with tool tracing, GitHub Action | A PR triggers a round and gets a comment |
| 8 | Teams, roles, comments, shareable reports, cost caps, docs, landing page with medium-size faces, demo bot | Public demo and README ready |

Cut order if time runs out: teams, then agent tool tracing, then CI thresholds beyond pass/fail.

## 11. Risks

- **Validator reliability.** An LLM judge can be wrong. Mitigate with the golden set, structured output, a different-family model and showing evidence with every score.
- **Cost surprise.** Rounds multiply calls (personas x 3 runs x turns plus validators). Mitigate with per-round budget caps and estimates before running.
- **Private bots.** The local runner is the answer. It must be dead simple to install.
- **Scope.** Feature rich plus 8 weeks is tight. Follow the cut order.
- **Face system for generated personas.** Hand-drawn quality is hard to keep when parts are assembled. Mitigate with a constrained parts library and the hand-tuned presets.
- **Adversarial persona misuse.** Limit it to the user's own project endpoints.

## 12. Open questions for the owner

1. ~~Product name~~: decided, Humbug (section 14). Domain not chosen yet; the owner chose not to check availability for now.
2. Open-source license for the SDK, CLI and runner (MIT or Apache-2.0?). The hosted app stays closed in open-core.
3. ~~Auth provider~~: decided, Clerk.
4. ~~Hosting~~: decided, Vercel plus Render (2026-12-07; was Railway).
5. Should rounds be able to test the bot's multi-turn memory, such as a persona that comes back the next day? (not in this plan)
6. How much of the skill's text (briefs, validator prompts) can be reused verbatim, since it is the owner's own work? Assumed yes.

## 13. Notes for the next agent

- Read `prototypes/persona-faces.html` before touching any visual work. The face system there is hand-built SVG: wobbled Catmull-Rom paths, a seeded random generator, three pre-computed jitter frames per stroke and level-of-detail by size class. Extract it into `packages/faces`; do not redesign it.
- The reference skill lives in the owner's `roro-ai-toolkit/skills/rudra016/conversational-persona-testing`. It is the behavioural spec for scoring.
- Do not copy other products' looks. References were taste only.
- Keep the user's persona workflow hands-off: generated first, editable later.
- The owner prefers fast prototypes and "to and fro" iteration before plans change.

## 14. Naming

Style (from the owner): Rockstar Games naming, as in the GTA 6 phone apps (WAINK, BuckMe, RydeMe, WhatUp, Snapmatic). Cheeky double meanings, dropped letters, slang, satirical corporate names. Safe for work, because this also goes on a CV. The **platform** name must not say "bot": bots are only the v1 target.

### Name bank for bots and personas (saved, owner likes these)
| Name | Note |
|---|---|
| Hecklr | Dropped vowel. "Get heckled in private, not in public." |
| WhoDis | Slang. "New users, who dis?" |
| Pesterly | Fake-startup ending. "Professionally annoying since 2026." |
| UsualSuspects | Crime-film nod; ties to Rounds and a face lineup. |
| RoastMe | "-Me" pattern. Clashes with a large subreddit. |
| NonGrata | From *persona non grata*. |
| Fakefolk | "Real complaints. Fake people." |
| Mockery | Clashes with the PHP testing library. |
| Bothered | Hidden "bot". "Somebody has to be." |
| Mugshot | Built on the faces. "Every bug has a face." |

### Platform name: **Humbug** (decided 2026-12-05)
Other candidates considered: Fakersfield, San Persona, RiffRaff, Phonies, DummyCo, Strangers Inc., Mobstr, Hoi Polloi, Joe Public. Spelled "Humbug", not "HumBug": Rockstar capitalises the middle only for two-word mashups (RydeMe, WhatUp).

