-- +goose Up
-- Plans (plan.md 5a): a workspace without its own provider key runs on the
-- platform's keys, up to its plan's monthly allowance. Billing comes later.
ALTER TABLE workspaces ADD COLUMN plan text NOT NULL DEFAULT 'free';

-- One row per model call, whichever key paid for it.
CREATE TABLE llm_usage (
    id            bigserial PRIMARY KEY,
    workspace_id  text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    provider      text NOT NULL,
    model         text NOT NULL,
    role          text NOT NULL,                -- caller | validator | analysis
    key_source    text NOT NULL CHECK (key_source IN ('workspace', 'platform')),
    input_tokens  integer NOT NULL,
    output_tokens integer NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX llm_usage_workspace_idx ON llm_usage (workspace_id, created_at);

-- +goose Down
DROP TABLE llm_usage;
ALTER TABLE workspaces DROP COLUMN plan;
