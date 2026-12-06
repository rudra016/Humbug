-- +goose Up
-- Project API tokens for coding agents, and the daily cap on the rechecks
-- they start (plan.md section 7a).
CREATE TABLE project_tokens (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name         text NOT NULL,
    prefix       text NOT NULL,               -- the first characters, to tell tokens apart
    token_hash   bytea NOT NULL UNIQUE,       -- sha256 of the token
    created_by   text REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);
CREATE INDEX project_tokens_project_idx ON project_tokens (project_id);

ALTER TABLE projects ADD COLUMN agent_daily_cap_microusd bigint NOT NULL DEFAULT 2000000
    CHECK (agent_daily_cap_microusd >= 0);
ALTER TABLE rounds ADD COLUMN started_by_token uuid REFERENCES project_tokens(id);
CREATE INDEX rounds_started_by_token_idx ON rounds (project_id, created_at) WHERE started_by_token IS NOT NULL;

-- Which round a model call was for, so a round's cost can be counted.
ALTER TABLE llm_usage ADD COLUMN round_id uuid REFERENCES rounds(id) ON DELETE SET NULL;
CREATE INDEX llm_usage_round_idx ON llm_usage (round_id) WHERE round_id IS NOT NULL;

-- +goose Down
DROP INDEX llm_usage_round_idx;
ALTER TABLE llm_usage DROP COLUMN round_id;
DROP INDEX rounds_started_by_token_idx;
ALTER TABLE rounds DROP COLUMN started_by_token;
ALTER TABLE projects DROP COLUMN agent_daily_cap_microusd;
DROP TABLE project_tokens;
