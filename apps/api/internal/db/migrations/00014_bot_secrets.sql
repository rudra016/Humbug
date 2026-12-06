-- +goose Up
-- Secrets a project's bot config refers to as ${NAME} (hb-107): API keys,
-- login credentials. Encrypted like provider keys, never returned.
CREATE TABLE project_bot_secrets (
    project_id  uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name        text        NOT NULL CHECK (name ~ '^[A-Z][A-Z0-9_]{0,63}$'),
    ciphertext  bytea       NOT NULL,
    wrapped_dek bytea       NOT NULL,
    updated_by  text,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, name)
);

-- +goose Down
DROP TABLE project_bot_secrets;
