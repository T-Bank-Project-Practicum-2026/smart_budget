-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;

-- Keep this mapping aligned with app.entity_uuid for legacy Kafka and Connect IDs.
-- +goose StatementBegin
CREATE FUNCTION notifications.entity_uuid(entity text, public_id text) RETURNS uuid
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

ALTER TABLE notifications.subscriptions
    ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('subscription', id)) STORED,
    ADD COLUMN user_id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('user', user_id)) STORED NOT NULL,
    ADD COLUMN session_id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('session', session_id)) STORED NOT NULL;
ALTER TABLE notifications.inbox ADD COLUMN id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('notification', id)) STORED;
ALTER TABLE notifications.jobs
    ADD COLUMN event_id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('notification', event_id)) STORED,
    ADD COLUMN subscription_id_uuid uuid GENERATED ALWAYS AS (notifications.entity_uuid('subscription', subscription_id)) STORED;

ALTER TABLE notifications.jobs DROP CONSTRAINT jobs_event_id_fkey, DROP CONSTRAINT jobs_subscription_id_fkey;
ALTER TABLE notifications.subscriptions DROP CONSTRAINT subscriptions_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE notifications.inbox DROP CONSTRAINT inbox_pkey, ADD PRIMARY KEY (id_uuid), ADD UNIQUE (id);
ALTER TABLE notifications.jobs DROP CONSTRAINT jobs_pkey,
    ADD PRIMARY KEY (event_id_uuid, subscription_id_uuid), ADD UNIQUE (event_id, subscription_id);
ALTER TABLE notifications.jobs
    ADD FOREIGN KEY (event_id_uuid) REFERENCES notifications.inbox(id_uuid),
    ADD FOREIGN KEY (subscription_id_uuid) REFERENCES notifications.subscriptions(id_uuid) ON DELETE CASCADE;

CREATE INDEX ON notifications.subscriptions(user_id_uuid);
CREATE INDEX ON notifications.jobs(subscription_id_uuid);

-- +goose Down
ALTER TABLE notifications.jobs DROP CONSTRAINT jobs_event_id_uuid_fkey, DROP CONSTRAINT jobs_subscription_id_uuid_fkey;
ALTER TABLE notifications.subscriptions DROP COLUMN id_uuid, DROP COLUMN user_id_uuid, DROP COLUMN session_id_uuid,
    DROP CONSTRAINT subscriptions_id_key, ADD PRIMARY KEY (id);
ALTER TABLE notifications.inbox DROP COLUMN id_uuid, DROP CONSTRAINT inbox_id_key, ADD PRIMARY KEY (id);
ALTER TABLE notifications.jobs DROP COLUMN event_id_uuid, DROP COLUMN subscription_id_uuid,
    DROP CONSTRAINT jobs_event_id_subscription_id_key, ADD PRIMARY KEY (event_id, subscription_id);
ALTER TABLE notifications.jobs
    ADD FOREIGN KEY (event_id) REFERENCES notifications.inbox(id),
    ADD FOREIGN KEY (subscription_id) REFERENCES notifications.subscriptions(id) ON DELETE CASCADE;

DROP FUNCTION notifications.entity_uuid(text, text);
