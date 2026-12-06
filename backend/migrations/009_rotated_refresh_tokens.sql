-- +goose Up
CREATE TABLE IF NOT EXISTS app.rotated_refresh_tokens (
    refresh_hash text PRIMARY KEY,
    session_id text NOT NULL REFERENCES app.auth_sessions(id) ON DELETE CASCADE
);

CREATE INDEX ON app.rotated_refresh_tokens (session_id);
GRANT SELECT, INSERT ON app.rotated_refresh_tokens TO budget_api;

-- +goose Down
DROP TABLE IF EXISTS app.rotated_refresh_tokens;
