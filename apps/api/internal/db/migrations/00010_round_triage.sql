-- Triage state per round (plan.md section 7a): when a done round's findings
-- were last turned into issues, and why the last attempt failed.

-- +goose Up
ALTER TABLE rounds
    ADD COLUMN triaged_at   timestamptz,
    ADD COLUMN triage_error text;

-- +goose Down
ALTER TABLE rounds DROP COLUMN triage_error, DROP COLUMN triaged_at;
