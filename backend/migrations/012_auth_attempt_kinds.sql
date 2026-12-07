-- +goose Up
ALTER TABLE app.auth_attempts
    ADD COLUMN kind text NOT NULL DEFAULT 'register' CHECK (kind IN ('register', 'login')),
    DROP CONSTRAINT auth_attempts_pkey,
    ADD PRIMARY KEY (kind, email_hash);

ALTER TABLE app.auth_attempts ALTER COLUMN kind DROP DEFAULT;

-- +goose Down
DELETE FROM app.auth_attempts WHERE kind = 'login';

ALTER TABLE app.auth_attempts
    DROP CONSTRAINT auth_attempts_pkey,
    DROP COLUMN kind,
    ADD PRIMARY KEY (email_hash);
