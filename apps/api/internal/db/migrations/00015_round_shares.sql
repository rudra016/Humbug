-- +goose Up
-- Read-only links to a round's report (plan.md 8, hb-134). Anyone with the
-- token sees the report and transcripts without signing in; deleting the
-- row turns the link off.
CREATE TABLE round_shares (
    round_id   uuid PRIMARY KEY REFERENCES rounds(id) ON DELETE CASCADE,
    token      text NOT NULL UNIQUE,
    created_by text REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE round_shares;
