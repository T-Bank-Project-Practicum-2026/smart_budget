-- +goose Up
CREATE TABLE IF NOT EXISTS app.categories (
    id text PRIMARY KEY,
    name text NOT NULL UNIQUE,
    color text NOT NULL CHECK (color ~ '^#[0-9A-Fa-f]{6}$')
);

INSERT INTO app.categories (id, name, color) VALUES
    ('groceries', 'Супермаркеты', '#16A34A'),
    ('dining', 'Кафе и рестораны', '#EA580C'),
    ('transport', 'Транспорт', '#2563EB'),
    ('health', 'Здоровье', '#DC2626'),
    ('shopping', 'Покупки', '#9333EA'),
    ('entertainment', 'Развлечения', '#DB2777'),
    ('other', 'Прочее', '#64748B');

GRANT SELECT ON app.categories TO budget_api;

ALTER TABLE app.operations
    ADD COLUMN category_id text REFERENCES app.categories(id),
    ADD COLUMN category_manual boolean NOT NULL DEFAULT false;

CREATE INDEX ON app.operations (user_id, occurred_at DESC, id DESC);

-- +goose Down
DROP INDEX app.operations_user_id_occurred_at_id_idx;
ALTER TABLE app.operations DROP COLUMN category_id, DROP COLUMN category_manual;
DROP TABLE IF EXISTS app.categories;
