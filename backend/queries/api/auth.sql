-- name: CreateUser :one
INSERT INTO app.users(id,email,password_hash,timezone) VALUES($1,$2,$3,$4)
RETURNING id,email,timezone,created_at;

-- name: FindUserByEmail :one
SELECT id,email,password_hash,timezone,created_at FROM app.users WHERE email=$1;

-- name: GetSessionProfile :one
SELECT u.id,u.email,u.timezone,u.created_at FROM app.users u
JOIN app.auth_sessions s ON s.user_id_uuid=u.id_uuid
WHERE s.id=$1 AND s.user_id=$2 AND s.revoked_at IS NULL AND s.expires_at>now();

-- name: CreateAuthSession :exec
INSERT INTO app.auth_sessions(id,user_id,refresh_hash,expires_at) VALUES($1,$2,$3,$4);

-- name: GetActiveSession :one
SELECT id,user_id,expires_at FROM app.auth_sessions
WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL AND expires_at>now();

-- name: RotateRefreshToken :one
UPDATE app.auth_sessions SET refresh_hash=sqlc.arg(new_hash)
WHERE refresh_hash=sqlc.arg(old_hash) AND revoked_at IS NULL AND expires_at>now()
RETURNING id,user_id,expires_at;

-- name: RevokeAuthSession :exec
UPDATE app.auth_sessions SET revoked_at=now() WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL;

-- name: RememberRotatedRefreshToken :exec
INSERT INTO app.rotated_refresh_tokens (refresh_hash, session_id) VALUES ($1, $2);

-- name: FindSessionForLogout :one
SELECT current_session.id, current_session.user_id FROM app.auth_sessions AS current_session WHERE current_session.refresh_hash = sqlc.arg(refresh_hash)
UNION ALL
SELECT s.id, s.user_id FROM app.rotated_refresh_tokens AS r
JOIN app.auth_sessions AS s ON s.id_uuid = r.session_id_uuid
WHERE r.refresh_hash = sqlc.arg(refresh_hash)
LIMIT 1;

-- name: LockLoginAttempts :exec
SELECT pg_advisory_xact_lock(hashtextextended('auth.login:' || sqlc.arg(email_hash)::text, 0));

-- name: CurrentAuthAttempts :one
SELECT COALESCE((
 SELECT attempts FROM app.auth_attempts
 WHERE kind=sqlc.arg(kind) AND email_hash=sqlc.arg(email_hash)
 AND window_start>statement_timestamp()-sqlc.arg(window_seconds)::integer*interval '1 second'
),0)::integer;

-- name: RecordAuthAttempt :one
INSERT INTO app.auth_attempts(kind,email_hash,window_start,attempts)
VALUES(sqlc.arg(kind),sqlc.arg(email_hash),statement_timestamp(),1)
ON CONFLICT (kind,email_hash) DO UPDATE SET
 attempts=CASE
    WHEN app.auth_attempts.window_start<=excluded.window_start-sqlc.arg(window_seconds)::integer*interval '1 second' THEN 1
    ELSE least(app.auth_attempts.attempts+1,sqlc.arg(max_attempts)::integer)
 END,
 window_start=CASE
    WHEN app.auth_attempts.window_start<=excluded.window_start-sqlc.arg(window_seconds)::integer*interval '1 second' THEN excluded.window_start
    ELSE app.auth_attempts.window_start
 END
RETURNING attempts;
