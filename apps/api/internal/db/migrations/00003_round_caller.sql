-- +goose Up
-- The model that plays the personas, {"family": "openai", "model": "gpt-4.1-mini"},
-- and the cap on persona turns per conversation.
ALTER TABLE rounds
    ADD COLUMN caller    jsonb   NOT NULL DEFAULT '{}',
    ADD COLUMN max_turns integer NOT NULL DEFAULT 16 CHECK (max_turns BETWEEN 2 AND 40);
CREATE INDEX runs_round_idx ON runs (round_id);

-- +goose Down
DROP INDEX runs_round_idx;
ALTER TABLE rounds DROP COLUMN max_turns, DROP COLUMN caller;
