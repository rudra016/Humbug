-- +goose Up
-- The model that scores a round, {"family": "anthropic", "model": "claude-opus-5-5"};
-- '{}' for rounds from before scoring, which finish without it.
ALTER TABLE rounds ADD COLUMN validator jsonb NOT NULL DEFAULT '{}';

-- Scoring state per pinned persona. score_gen goes up when a retry clears a
-- persona's scores, so a score job that started before the retry can't commit.
ALTER TABLE round_personas
    ADD COLUMN scored_at timestamptz,
    ADD COLUMN score_gen integer NOT NULL DEFAULT 0;

-- One score per run and validator; one per-persona score (same_actions) per round.
CREATE UNIQUE INDEX scores_run_validator_key ON scores (run_id, validator) WHERE run_id IS NOT NULL;
CREATE UNIQUE INDEX scores_persona_validator_key ON scores (round_id, persona_id, validator) WHERE run_id IS NULL;

-- A validator that couldn't produce a score (model error, refusal, bad answer).
CREATE TABLE score_errors (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    round_id   uuid NOT NULL REFERENCES rounds(id) ON DELETE CASCADE,
    persona_id uuid NOT NULL REFERENCES personas(id) ON DELETE CASCADE,
    run_id     uuid REFERENCES runs(id) ON DELETE CASCADE,
    validator  text NOT NULL,
    error      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX score_errors_round_idx ON score_errors (round_id, persona_id);

-- +goose Down
DROP TABLE score_errors;
DROP INDEX scores_persona_validator_key;
DROP INDEX scores_run_validator_key;
ALTER TABLE round_personas DROP COLUMN score_gen, DROP COLUMN scored_at;
ALTER TABLE rounds DROP COLUMN validator;
