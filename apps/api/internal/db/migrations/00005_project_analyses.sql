-- +goose Up
-- One analysis of a project's bot: the agent's probes and the profile it wrote.
CREATE TABLE project_analyses (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id     uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    version        integer NOT NULL,
    status         text NOT NULL DEFAULT 'queued'
                   CHECK (status IN ('queued', 'running', 'done', 'failed')),
    model          jsonb NOT NULL,
    probes         jsonb NOT NULL DEFAULT '[]',
    profile        jsonb,
    error          text,
    prompt_version text NOT NULL DEFAULT '',
    input_tokens   integer NOT NULL DEFAULT 0,
    output_tokens  integer NOT NULL DEFAULT 0,
    created_by     text REFERENCES users(id) ON DELETE SET NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    started_at     timestamptz,
    finished_at    timestamptz,
    UNIQUE (project_id, version)
);

-- +goose Down
DROP TABLE project_analyses;
