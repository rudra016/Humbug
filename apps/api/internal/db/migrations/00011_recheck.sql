-- +goose Up
-- Rechecks (plan.md section 7a): a round that reruns some personas of an
-- earlier round with the same frozen briefs and models, plus one baseline
-- persona that passed there.
ALTER TABLE rounds ADD COLUMN recheck_of uuid REFERENCES rounds(id) ON DELETE SET NULL;
CREATE INDEX rounds_recheck_of_idx ON rounds (recheck_of) WHERE recheck_of IS NOT NULL;
ALTER TABLE round_personas ADD COLUMN baseline boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE round_personas DROP COLUMN baseline;
DROP INDEX rounds_recheck_of_idx;
ALTER TABLE rounds DROP COLUMN recheck_of;
