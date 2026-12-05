-- +goose Up
-- What the validators expect from the bot for this persona. Kept apart from
-- the brief: a caller that knows the expected answer steers the bot to it.
ALTER TABLE persona_versions ADD COLUMN expected text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE persona_versions DROP COLUMN expected;
