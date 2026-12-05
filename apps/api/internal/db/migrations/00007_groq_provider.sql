-- +goose Up
-- Groq as a model provider (hb-52).
ALTER TABLE provider_keys DROP CONSTRAINT provider_keys_provider_check;
ALTER TABLE provider_keys ADD CONSTRAINT provider_keys_provider_check
    CHECK (provider IN ('anthropic', 'openai', 'gemini', 'groq'));

-- +goose Down
DELETE FROM provider_keys WHERE provider = 'groq';
ALTER TABLE provider_keys DROP CONSTRAINT provider_keys_provider_check;
ALTER TABLE provider_keys ADD CONSTRAINT provider_keys_provider_check
    CHECK (provider IN ('anthropic', 'openai', 'gemini'));
