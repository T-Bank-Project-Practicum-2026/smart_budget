-- name: PruneSubscriptions :execrows
DELETE FROM notifications.subscriptions WHERE id IN (
 SELECT id FROM notifications.subscriptions WHERE expires_at<=now() LIMIT 500
);

-- name: PruneJobs :execrows
DELETE FROM notifications.jobs WHERE (event_id_uuid,subscription_id_uuid) IN (
 SELECT j.event_id_uuid,j.subscription_id_uuid FROM notifications.jobs j JOIN notifications.inbox i ON i.id_uuid=j.event_id_uuid
 WHERE i.received_at<now()-interval '30 days' LIMIT 500
);

-- name: PruneInbox :execrows
DELETE FROM notifications.inbox WHERE id IN (
 SELECT i.id FROM notifications.inbox i WHERE i.received_at<now()-interval '30 days'
 AND NOT EXISTS (SELECT 1 FROM notifications.jobs j WHERE j.event_id_uuid=i.id_uuid) LIMIT 500
);

-- name: PruneRejectedEvents :execrows
DELETE FROM notifications.rejected_events WHERE (topic,partition,record_offset) IN (
 SELECT topic,partition,record_offset FROM notifications.rejected_events WHERE received_at<now()-interval '30 days' LIMIT 500
);

-- name: DeliveryStatus :one
SELECT count(*) FILTER (WHERE state IN ('pending','sending'))::bigint AS pending,
 count(*) FILTER (WHERE state='failed')::bigint AS failed
FROM notifications.jobs;
