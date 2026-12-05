-- Runs are judged on outcome (plan.md section 7): resolved and recovery
-- replace plain_language, whose old scores stay.

-- +goose Up
ALTER TABLE scores DROP CONSTRAINT scores_validator_check;
ALTER TABLE scores ADD CONSTRAINT scores_validator_check
    CHECK (validator IN ('resolved', 'understanding', 'only_asked', 'recovery', 'same_actions', 'plain_language'));

-- +goose Down
DELETE FROM scores WHERE validator IN ('resolved', 'recovery');
ALTER TABLE scores DROP CONSTRAINT scores_validator_check;
ALTER TABLE scores ADD CONSTRAINT scores_validator_check
    CHECK (validator IN ('understanding', 'only_asked', 'same_actions', 'plain_language'));
