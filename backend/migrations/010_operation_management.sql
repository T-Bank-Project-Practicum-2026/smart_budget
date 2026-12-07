-- +goose Up
ALTER TABLE app.operations
    ADD COLUMN source text NOT NULL DEFAULT 'tbank_csv',
    ADD COLUMN ignored boolean NOT NULL DEFAULT false,
    ADD COLUMN deleted_at timestamptz,
    ADD COLUMN original_merchant text,
    ADD COLUMN create_key text,
    ADD COLUMN create_hash text,
    ALTER COLUMN import_id DROP NOT NULL,
    ALTER COLUMN external_id DROP NOT NULL,
    ALTER COLUMN row_hash DROP NOT NULL;

UPDATE app.operations SET original_merchant = merchant;

ALTER TABLE app.operations
    ADD CONSTRAINT operations_source_fields CHECK (
        (source = 'tbank_csv' AND import_id IS NOT NULL AND external_id IS NOT NULL AND row_hash IS NOT NULL
            AND create_key IS NULL AND create_hash IS NULL)
        OR
        (source = 'manual' AND import_id IS NULL AND external_id IS NULL AND row_hash IS NULL
            AND original_merchant IS NULL AND create_key IS NOT NULL AND create_hash IS NOT NULL)
    ),
    ADD CONSTRAINT operations_create_key_unique UNIQUE (user_id, create_key);

CREATE VIEW app.budget_expenses AS
SELECT user_id, month, category_id, sum(-amount_kopecks::numeric) AS amount
FROM app.operations
WHERE deleted_at IS NULL AND NOT ignored AND currency = 'RUB' AND amount_kopecks < 0
GROUP BY user_id, month, category_id;

GRANT SELECT ON app.budget_expenses TO budget_api;

-- +goose Down
DROP VIEW app.budget_expenses;
ALTER TABLE app.operations
    DROP CONSTRAINT operations_source_fields,
    DROP CONSTRAINT operations_create_key_unique,
    DROP COLUMN source,
    DROP COLUMN ignored,
    DROP COLUMN deleted_at,
    DROP COLUMN original_merchant,
    DROP COLUMN create_key,
    DROP COLUMN create_hash,
    ALTER COLUMN import_id SET NOT NULL,
    ALTER COLUMN external_id SET NOT NULL,
    ALTER COLUMN row_hash SET NOT NULL;
