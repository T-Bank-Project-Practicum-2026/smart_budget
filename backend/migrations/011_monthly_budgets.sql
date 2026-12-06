-- +goose Up
CREATE TABLE app.budgets (
    user_id text NOT NULL,
    month date NOT NULL,
    planned_income_kopecks bigint NOT NULL CHECK (planned_income_kopecks >= 0),
    mode text NOT NULL CHECK (mode IN ('fixed', 'percent')),
    PRIMARY KEY (user_id, month),
    FOREIGN KEY (user_id, month) REFERENCES app.ledger_periods(user_id, month)
);

CREATE TABLE app.budget_limits (
    user_id text NOT NULL,
    month date NOT NULL,
    category_id text NOT NULL REFERENCES app.categories(id),
    limit_kopecks bigint NOT NULL CHECK (limit_kopecks >= 0),
    share_bps integer CHECK (share_bps BETWEEN 0 AND 10000),
    PRIMARY KEY (user_id, month, category_id),
    FOREIGN KEY (user_id, month) REFERENCES app.budgets(user_id, month)
);

ALTER TABLE app.notifications
    ADD COLUMN kind text NOT NULL DEFAULT 'test' CHECK (kind IN ('test', 'budget_threshold')),
    DROP CONSTRAINT notifications_user_id_request_key_key,
    ADD CONSTRAINT notifications_kind_key_unique UNIQUE (user_id, kind, request_key);

GRANT SELECT, INSERT, UPDATE ON app.budgets TO budget_api;
GRANT SELECT, INSERT, DELETE ON app.budget_limits TO budget_api;

-- +goose Down
ALTER TABLE app.notifications
    DROP CONSTRAINT notifications_kind_key_unique,
    DROP COLUMN kind,
    ADD UNIQUE (user_id, request_key);
DROP TABLE app.budget_limits, app.budgets;
