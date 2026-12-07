-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;

-- Notification records use this same namespace formula in their own schema.
-- +goose StatementBegin
CREATE FUNCTION app.entity_uuid(entity text, public_id text) RETURNS uuid
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT CASE
        WHEN public_id COLLATE "C" ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
            THEN public_id::uuid
        ELSE public.uuid_generate_v5(
            public.uuid_generate_v5('c608fc28-4edf-4773-86dc-0be2cc0657af'::uuid, entity), public_id
        )
    END;
$$;
-- +goose StatementEnd

-- Stored UUID keys preserve opaque public identifiers and their text ordering.
ALTER TABLE app.users ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', id)) STORED;
ALTER TABLE app.auth_sessions
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('session', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL;
ALTER TABLE app.rotated_refresh_tokens
    ADD COLUMN session_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('session', session_id)) STORED NOT NULL;
ALTER TABLE app.notifications
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('notification', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL;
ALTER TABLE app.outbox ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('notification', id)) STORED;
ALTER TABLE app.ledger_periods
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED;
ALTER TABLE app.budgets ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED;
ALTER TABLE app.budget_limits ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED;
ALTER TABLE app.audit_log
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('audit', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL,
    ADD COLUMN actor_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', actor_id)) STORED NOT NULL;
ALTER TABLE app.imports
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('import', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL;
ALTER TABLE app.operations
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('operation', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL,
    ADD COLUMN import_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('import', import_id)) STORED;
ALTER TABLE app.goals
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('goal', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('user', user_id)) STORED NOT NULL;
ALTER TABLE app.goal_contributions
    ADD COLUMN goal_id_uuid uuid GENERATED ALWAYS AS (app.entity_uuid('goal', goal_id)) STORED NOT NULL;

ALTER TABLE app.auth_sessions DROP CONSTRAINT auth_sessions_user_id_fkey;
ALTER TABLE app.rotated_refresh_tokens DROP CONSTRAINT rotated_refresh_tokens_session_id_fkey;
ALTER TABLE app.notifications DROP CONSTRAINT notifications_user_id_fkey;
ALTER TABLE app.outbox DROP CONSTRAINT outbox_id_fkey;
ALTER TABLE app.ledger_periods DROP CONSTRAINT ledger_periods_user_id_fkey;
ALTER TABLE app.budgets DROP CONSTRAINT budgets_user_id_month_fkey;
ALTER TABLE app.budget_limits DROP CONSTRAINT budget_limits_user_id_month_fkey;
ALTER TABLE app.audit_log DROP CONSTRAINT audit_log_user_id_fkey, DROP CONSTRAINT audit_log_actor_id_fkey;
ALTER TABLE app.imports DROP CONSTRAINT imports_user_id_fkey;
ALTER TABLE app.operations DROP CONSTRAINT operations_user_id_fkey, DROP CONSTRAINT operations_import_id_fkey;
ALTER TABLE app.goals DROP CONSTRAINT goals_user_id_fkey;
ALTER TABLE app.goal_contributions DROP CONSTRAINT goal_contributions_goal_id_fkey;

ALTER TABLE app.users DROP CONSTRAINT users_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.auth_sessions DROP CONSTRAINT auth_sessions_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.notifications DROP CONSTRAINT notifications_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.outbox DROP CONSTRAINT outbox_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.ledger_periods DROP CONSTRAINT ledger_periods_pkey,
    ADD PRIMARY KEY (user_id_uuid, month), ADD UNIQUE (user_id, month);
ALTER TABLE app.budgets DROP CONSTRAINT budgets_pkey,
    ADD PRIMARY KEY (user_id_uuid, month), ADD UNIQUE (user_id, month);
ALTER TABLE app.budget_limits DROP CONSTRAINT budget_limits_pkey,
    ADD PRIMARY KEY (user_id_uuid, month, category_id), ADD UNIQUE (user_id, month, category_id);
ALTER TABLE app.audit_log DROP CONSTRAINT audit_log_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.imports DROP CONSTRAINT imports_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.operations DROP CONSTRAINT operations_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE app.goals DROP CONSTRAINT goals_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);

ALTER TABLE app.auth_sessions ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.rotated_refresh_tokens ADD FOREIGN KEY (session_id_uuid) REFERENCES app.auth_sessions(id_uuid) ON DELETE CASCADE;
ALTER TABLE app.notifications ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.outbox ADD FOREIGN KEY (id_uuid) REFERENCES app.notifications(id_uuid);
ALTER TABLE app.ledger_periods ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.budgets ADD FOREIGN KEY (user_id_uuid, month) REFERENCES app.ledger_periods(user_id_uuid, month);
ALTER TABLE app.budget_limits ADD FOREIGN KEY (user_id_uuid, month) REFERENCES app.budgets(user_id_uuid, month);
ALTER TABLE app.audit_log
    ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid),
    ADD FOREIGN KEY (actor_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.imports ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.operations
    ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid),
    ADD FOREIGN KEY (import_id_uuid) REFERENCES app.imports(id_uuid);
ALTER TABLE app.goals ADD FOREIGN KEY (user_id_uuid) REFERENCES app.users(id_uuid);
ALTER TABLE app.goal_contributions ADD FOREIGN KEY (goal_id_uuid) REFERENCES app.goals(id_uuid) ON DELETE CASCADE;

CREATE INDEX ON app.rotated_refresh_tokens(session_id_uuid);
CREATE INDEX ON app.goal_contributions(goal_id_uuid);

-- +goose Down
ALTER TABLE app.auth_sessions DROP CONSTRAINT auth_sessions_user_id_uuid_fkey;
ALTER TABLE app.rotated_refresh_tokens DROP CONSTRAINT rotated_refresh_tokens_session_id_uuid_fkey;
ALTER TABLE app.notifications DROP CONSTRAINT notifications_user_id_uuid_fkey;
ALTER TABLE app.outbox DROP CONSTRAINT outbox_id_uuid_fkey;
ALTER TABLE app.ledger_periods DROP CONSTRAINT ledger_periods_user_id_uuid_fkey;
ALTER TABLE app.budgets DROP CONSTRAINT budgets_user_id_uuid_month_fkey;
ALTER TABLE app.budget_limits DROP CONSTRAINT budget_limits_user_id_uuid_month_fkey;
ALTER TABLE app.audit_log DROP CONSTRAINT audit_log_user_id_uuid_fkey, DROP CONSTRAINT audit_log_actor_id_uuid_fkey;
ALTER TABLE app.imports DROP CONSTRAINT imports_user_id_uuid_fkey;
ALTER TABLE app.operations DROP CONSTRAINT operations_user_id_uuid_fkey, DROP CONSTRAINT operations_import_id_uuid_fkey;
ALTER TABLE app.goals DROP CONSTRAINT goals_user_id_uuid_fkey;
ALTER TABLE app.goal_contributions DROP CONSTRAINT goal_contributions_goal_id_uuid_fkey;

ALTER TABLE app.users DROP COLUMN id_uuid, DROP CONSTRAINT users_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.auth_sessions DROP COLUMN id_uuid, DROP COLUMN user_id_uuid,
    DROP CONSTRAINT auth_sessions_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.rotated_refresh_tokens DROP COLUMN session_id_uuid;
ALTER TABLE app.notifications DROP COLUMN id_uuid, DROP COLUMN user_id_uuid,
    DROP CONSTRAINT notifications_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.outbox DROP COLUMN id_uuid, DROP CONSTRAINT outbox_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.ledger_periods DROP COLUMN user_id_uuid,
    DROP CONSTRAINT ledger_periods_user_id_month_key, ADD PRIMARY KEY (user_id, month);
ALTER TABLE app.budgets DROP COLUMN user_id_uuid,
    DROP CONSTRAINT budgets_user_id_month_key, ADD PRIMARY KEY (user_id, month);
ALTER TABLE app.budget_limits DROP COLUMN user_id_uuid,
    DROP CONSTRAINT budget_limits_user_id_month_category_id_key, ADD PRIMARY KEY (user_id, month, category_id);
ALTER TABLE app.audit_log DROP COLUMN id_uuid, DROP COLUMN user_id_uuid, DROP COLUMN actor_id_uuid,
    DROP CONSTRAINT audit_log_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.imports DROP COLUMN id_uuid, DROP COLUMN user_id_uuid,
    DROP CONSTRAINT imports_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.operations DROP COLUMN id_uuid, DROP COLUMN user_id_uuid, DROP COLUMN import_id_uuid,
    DROP CONSTRAINT operations_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.goals DROP COLUMN id_uuid, DROP COLUMN user_id_uuid,
    DROP CONSTRAINT goals_id_key, ADD PRIMARY KEY (id);
ALTER TABLE app.goal_contributions DROP COLUMN goal_id_uuid;

ALTER TABLE app.auth_sessions ADD FOREIGN KEY (user_id) REFERENCES app.users(id);
ALTER TABLE app.rotated_refresh_tokens ADD FOREIGN KEY (session_id) REFERENCES app.auth_sessions(id) ON DELETE CASCADE;
ALTER TABLE app.notifications ADD FOREIGN KEY (user_id) REFERENCES app.users(id);
ALTER TABLE app.outbox ADD FOREIGN KEY (id) REFERENCES app.notifications(id);
ALTER TABLE app.ledger_periods ADD FOREIGN KEY (user_id) REFERENCES app.users(id);
ALTER TABLE app.budgets ADD FOREIGN KEY (user_id, month) REFERENCES app.ledger_periods(user_id, month);
ALTER TABLE app.budget_limits ADD FOREIGN KEY (user_id, month) REFERENCES app.budgets(user_id, month);
ALTER TABLE app.audit_log ADD FOREIGN KEY (user_id) REFERENCES app.users(id), ADD FOREIGN KEY (actor_id) REFERENCES app.users(id);
ALTER TABLE app.imports ADD FOREIGN KEY (user_id) REFERENCES app.users(id);
ALTER TABLE app.operations ADD FOREIGN KEY (user_id) REFERENCES app.users(id), ADD FOREIGN KEY (import_id) REFERENCES app.imports(id);
ALTER TABLE app.goals ADD FOREIGN KEY (user_id) REFERENCES app.users(id);
ALTER TABLE app.goal_contributions ADD FOREIGN KEY (goal_id) REFERENCES app.goals(id) ON DELETE CASCADE;

DROP FUNCTION app.entity_uuid(text, text);
