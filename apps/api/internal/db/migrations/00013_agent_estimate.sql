-- +goose Up
-- What an agent recheck was estimated to cost when it started, so rechecks
-- still running count toward the cap before their usage is recorded.
ALTER TABLE rounds ADD COLUMN agent_estimate_microusd bigint;

-- +goose Down
ALTER TABLE rounds DROP COLUMN agent_estimate_microusd;
