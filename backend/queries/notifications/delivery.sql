-- name: ClaimDelivery :one
WITH candidate AS (
  SELECT event_id_uuid,subscription_id_uuid FROM notifications.jobs
  WHERE (state='pending' AND next_at<=now()) OR (state='sending' AND lease_until<now())
  ORDER BY next_at LIMIT 1 FOR UPDATE SKIP LOCKED
)
UPDATE notifications.jobs j
SET state='sending',attempts=j.attempts+1,lease_token=sqlc.arg(lease_token)::text,lease_until=now()+interval '60 seconds'
FROM candidate c WHERE j.event_id_uuid=c.event_id_uuid AND j.subscription_id_uuid=c.subscription_id_uuid
RETURNING j.event_id,j.subscription_id,j.attempts;

-- name: GetDelivery :one
SELECT i.payload,s.endpoint,s.p256dh,s.auth,s.user_id,s.session_id,s.expires_at FROM notifications.inbox i, notifications.subscriptions s
WHERE i.id_uuid=notifications.entity_uuid('notification', sqlc.arg(event_id)::text)
  AND s.id_uuid=notifications.entity_uuid('subscription', sqlc.arg(subscription_id)::text);

-- name: CompleteDelivery :exec
UPDATE notifications.jobs
SET state=sqlc.arg(state),last_status=sqlc.arg(last_status)::integer,last_error=sqlc.arg(last_error)::text,next_at=sqlc.arg(next_at),lease_token=NULL,lease_until=NULL
WHERE event_id_uuid=notifications.entity_uuid('notification', sqlc.arg(event_id)::text)
  AND subscription_id_uuid=notifications.entity_uuid('subscription', sqlc.arg(subscription_id)::text)
  AND lease_token=sqlc.arg(lease_token)::text;
