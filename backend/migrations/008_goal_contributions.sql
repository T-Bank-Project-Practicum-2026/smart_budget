-- +goose Up
CREATE TABLE IF NOT EXISTS app.goal_contributions (
    goal_id text NOT NULL REFERENCES app.goals(id) ON DELETE CASCADE,
    request_key text,
    amount_kopecks bigint NOT NULL CHECK (amount_kopecks > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (goal_id, request_key)
);

INSERT INTO app.goal_contributions (goal_id, amount_kopecks, created_at)
SELECT id, current_kopecks, updated_at FROM app.goals WHERE current_kopecks > 0;

GRANT SELECT, INSERT ON app.goal_contributions TO budget_api;

-- +goose Down
DROP TABLE IF EXISTS app.goal_contributions;
