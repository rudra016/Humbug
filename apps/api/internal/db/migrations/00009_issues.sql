-- Issues: problems rounds found in the bot, tracked across rounds (plan.md
-- section 7a). A triage pass after scoring groups validator findings into
-- issues; each issue keeps the turns that show it as evidence.

-- +goose Up
CREATE TABLE issues (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title            text NOT NULL,
    summary          text NOT NULL DEFAULT '',
    severity         text NOT NULL CHECK (severity IN ('high', 'medium', 'low')),
    -- Where the problem probably lives. data covers facts, knowledge and
    -- account data; test_artifact is the harness or the persona, not the bot.
    cause            text NOT NULL CHECK (cause IN ('prompt', 'tool', 'data', 'test_artifact', 'unknown')),
    status           text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'fixed', 'dismissed')),
    dismissed_reason text,
    first_round_id   uuid REFERENCES rounds(id) ON DELETE SET NULL,
    last_round_id    uuid REFERENCES rounds(id) ON DELETE SET NULL,
    -- The recheck round that confirmed the fix.
    fixed_round_id   uuid REFERENCES rounds(id) ON DELETE SET NULL,
    -- Who last dismissed or reopened it.
    status_by        text REFERENCES users(id) ON DELETE SET NULL,
    model            text NOT NULL DEFAULT '',
    prompt_version   text NOT NULL DEFAULT '',
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'dismissed') = (dismissed_reason IS NOT NULL))
);
CREATE INDEX issues_project_idx ON issues (project_id, status, updated_at DESC);

-- One turn that shows an issue. run_id is null for evidence that spans a
-- persona's runs (same actions).
CREATE TABLE issue_evidence (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    issue_id   uuid NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
    round_id   uuid NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
    run_id     uuid REFERENCES runs(id) ON DELETE CASCADE,
    persona_id uuid NOT NULL REFERENCES personas(id) ON DELETE CASCADE,
    turn       integer,
    quote      text NOT NULL DEFAULT '',
    note       text NOT NULL DEFAULT '',
    validator  text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX issue_evidence_issue_idx ON issue_evidence (issue_id);
CREATE INDEX issue_evidence_round_idx ON issue_evidence (round_id);

-- +goose Down
DROP TABLE issue_evidence;
DROP TABLE issues;
