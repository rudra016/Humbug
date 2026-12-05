-- +goose Up

-- People and workspaces are owned by Clerk and mirrored here (webhooks plus
-- just-in-time sync on first request), so ids are Clerk's ids.
CREATE TABLE users (
    id          text PRIMARY KEY,               -- Clerk user id (user_...)
    email       text,
    name        text,
    image_url   text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE workspaces (
    id          text PRIMARY KEY,               -- Clerk organization id (org_...)
    name        text NOT NULL,
    slug        text,
    image_url   text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE workspace_members (
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id      text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role         text NOT NULL CHECK (role IN ('owner', 'admin', 'member', 'viewer')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id, user_id)
);
CREATE INDEX workspace_members_user_idx ON workspace_members (user_id);

CREATE TABLE projects (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         text NOT NULL,
    slug         text NOT NULL,
    bot_config   jsonb NOT NULL DEFAULT '{}',   -- adapter type, endpoint or command, auth ref
    bot_context  text,                          -- system prompt, docs or tool schemas the user pasted
    bot_profile  jsonb,                         -- output of the analyze step
    created_by   text REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, slug)
);

CREATE TABLE personas (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    archetype       text NOT NULL,              -- one of the 13 archetype ids
    name            text NOT NULL,
    enabled         boolean NOT NULL DEFAULT true,
    current_version integer NOT NULL DEFAULT 1,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX personas_project_idx ON personas (project_id);

-- Every edit creates a new version. Rounds pin versions so before/after stays fair.
CREATE TABLE persona_versions (
    persona_id    uuid NOT NULL REFERENCES personas(id) ON DELETE CASCADE,
    version       integer NOT NULL,
    brief         text NOT NULL,
    traits        jsonb NOT NULL DEFAULT '{}',
    unknown_terms text[] NOT NULL DEFAULT '{}',
    face_spec     jsonb NOT NULL DEFAULT '{}',
    source        text NOT NULL CHECK (source IN ('generated', 'edited')),
    created_by    text REFERENCES users(id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (persona_id, version)
);

CREATE TABLE rounds (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id        uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    label             text NOT NULL,
    status            text NOT NULL DEFAULT 'pending'
                      CHECK (status IN ('pending', 'running', 'scoring', 'done', 'failed', 'cancelled')),
    baseline_round_id uuid REFERENCES rounds(id) ON DELETE SET NULL,
    bot_snapshot      jsonb NOT NULL DEFAULT '{}', -- git sha, config hash or free text
    repeats           integer NOT NULL DEFAULT 3 CHECK (repeats BETWEEN 1 AND 10),
    runner            text NOT NULL DEFAULT 'hosted' CHECK (runner IN ('hosted', 'local')),
    budget_cents      integer,
    created_by        text REFERENCES users(id) ON DELETE SET NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    started_at        timestamptz,
    finished_at       timestamptz
);
CREATE INDEX rounds_project_idx ON rounds (project_id, created_at DESC);

-- The persona versions pinned for a round.
CREATE TABLE round_personas (
    round_id        uuid NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
    persona_id      uuid NOT NULL,
    persona_version integer NOT NULL,
    PRIMARY KEY (round_id, persona_id),
    FOREIGN KEY (persona_id, persona_version) REFERENCES persona_versions(persona_id, version)
);

-- One conversation: persona x repeat index.
CREATE TABLE runs (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    round_id       uuid NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
    persona_id     uuid NOT NULL REFERENCES personas(id) ON DELETE CASCADE,
    repeat_index   integer NOT NULL,
    status         text NOT NULL DEFAULT 'queued'
                   CHECK (status IN ('queued', 'running', 'done', 'failed', 'cancelled')),
    transcript     jsonb NOT NULL DEFAULT '[]',
    tool_trace     jsonb NOT NULL DEFAULT '[]',
    input_tokens   integer NOT NULL DEFAULT 0,
    output_tokens  integer NOT NULL DEFAULT 0,
    cost_microusd  bigint NOT NULL DEFAULT 0,
    error          text,
    started_at     timestamptz,
    finished_at    timestamptz,
    UNIQUE (round_id, persona_id, repeat_index)
);

-- Validator output. run_id is null for per-persona validators (same actions across runs).
CREATE TABLE scores (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    round_id       uuid NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
    persona_id     uuid NOT NULL REFERENCES personas(id) ON DELETE CASCADE,
    run_id         uuid REFERENCES runs(id) ON DELETE CASCADE,
    validator      text NOT NULL
                   CHECK (validator IN ('understanding', 'only_asked', 'same_actions', 'plain_language')),
    verdict        text,                         -- PASS/FAIL, SAME/DIFFERENT
    value          integer,                      -- understanding 1..5
    reason         text NOT NULL DEFAULT '',
    evidence       jsonb NOT NULL DEFAULT '{}',
    model          text NOT NULL,
    prompt_version text NOT NULL,
    raw            jsonb NOT NULL DEFAULT '{}',
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX scores_round_idx ON scores (round_id, persona_id);

-- Bring-your-own provider keys, envelope encrypted (data key wrapped by ENCRYPTION_KEY).
CREATE TABLE provider_keys (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    provider     text NOT NULL CHECK (provider IN ('anthropic', 'openai', 'gemini')),
    ciphertext   bytea NOT NULL,
    wrapped_dek  bytea NOT NULL,
    last4        text NOT NULL,
    created_by   text REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, provider)
);

-- Machine tokens for the CLI, local runner and GitHub Action. Only the hash is stored.
CREATE TABLE api_tokens (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id   uuid REFERENCES projects(id) ON DELETE CASCADE,
    name         text NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('cli', 'runner', 'ci')),
    prefix       text NOT NULL,                  -- first chars, shown in the UI
    token_hash   bytea NOT NULL UNIQUE,          -- sha256 of the full token
    created_by   text REFERENCES users(id) ON DELETE SET NULL,
    last_used_at timestamptz,
    expires_at   timestamptz,
    revoked_at   timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE api_tokens;
DROP TABLE provider_keys;
DROP TABLE scores;
DROP TABLE runs;
DROP TABLE round_personas;
DROP TABLE rounds;
DROP TABLE persona_versions;
DROP TABLE personas;
DROP TABLE projects;
DROP TABLE workspace_members;
DROP TABLE workspaces;
DROP TABLE users;
