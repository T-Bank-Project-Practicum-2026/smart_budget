-- name: FindOperationsByExternalIDs :many
SELECT external_id,row_hash,merchant FROM app.operations
WHERE user_id=$1 AND external_id = ANY(sqlc.arg(external_ids)::text[]);

-- name: InsertOperations :copyfrom
INSERT INTO app.operations(id,user_id,import_id,external_id,occurred_at,month,amount_kopecks,currency,merchant,mcc,row_hash)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11);

-- name: ListCategories :many
SELECT id, name, color FROM app.categories ORDER BY name COLLATE "C", id;

-- name: CategoryExists :one
SELECT EXISTS (SELECT 1 FROM app.categories WHERE id = $1);

-- name: GetOperation :one
SELECT * FROM app.operations WHERE user_id = $1 AND id = $2;

-- name: SetOperationCategory :one
UPDATE app.operations
SET category_id = $3, category_manual = true
WHERE user_id = $1 AND id = $2
RETURNING *;

-- name: ListOperations :many
SELECT sqlc.embed(o), COALESCE(c.name, '')::text AS category_name
FROM app.operations AS o
LEFT JOIN app.categories AS c ON c.id = o.category_id
WHERE o.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(month)::date IS NULL OR o.month = sqlc.narg(month)::date)
  AND CASE sqlc.arg(category_filter)::text
      WHEN '' THEN true
      WHEN 'uncategorized' THEN o.category_id IS NULL
      ELSE o.category_id = sqlc.arg(category_filter)::text
  END
  AND (
    sqlc.arg(after_id)::text = ''
    OR CASE sqlc.arg(sort_by)::text
      WHEN 'category' THEN
        (o.category_id IS NULL) > sqlc.arg(after_uncategorized)::boolean
        OR ((o.category_id IS NULL) = sqlc.arg(after_uncategorized)::boolean AND
          CASE WHEN sqlc.arg(ascending)::boolean THEN
            (COALESCE(c.name, '') COLLATE "C", o.id) > (sqlc.arg(after_name)::text COLLATE "C", sqlc.arg(after_id)::text)
          ELSE
            (COALESCE(c.name, '') COLLATE "C", o.id) < (sqlc.arg(after_name)::text COLLATE "C", sqlc.arg(after_id)::text)
          END)
      WHEN 'amount' THEN
        CASE WHEN sqlc.arg(ascending)::boolean THEN
          (o.amount_kopecks, o.id) > (sqlc.arg(after_amount)::bigint, sqlc.arg(after_id)::text)
        ELSE
          (o.amount_kopecks, o.id) < (sqlc.arg(after_amount)::bigint, sqlc.arg(after_id)::text)
        END
      ELSE
        CASE WHEN sqlc.arg(ascending)::boolean THEN
          (o.occurred_at, o.id) > (sqlc.arg(after_time)::timestamptz, sqlc.arg(after_id)::text)
        ELSE
          (o.occurred_at, o.id) < (sqlc.arg(after_time)::timestamptz, sqlc.arg(after_id)::text)
        END
    END
  )
ORDER BY
  CASE WHEN sqlc.arg(sort_by)::text = 'category' THEN o.category_id IS NULL END,
  CASE WHEN sqlc.arg(sort_by)::text = 'category' AND sqlc.arg(ascending)::boolean THEN c.name END COLLATE "C" ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'category' AND NOT sqlc.arg(ascending)::boolean THEN c.name END COLLATE "C" DESC,
  CASE WHEN sqlc.arg(sort_by)::text = 'amount' AND sqlc.arg(ascending)::boolean THEN o.amount_kopecks END ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'amount' AND NOT sqlc.arg(ascending)::boolean THEN o.amount_kopecks END DESC,
  CASE WHEN sqlc.arg(sort_by)::text = 'occurredAt' AND sqlc.arg(ascending)::boolean THEN o.occurred_at END ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'occurredAt' AND NOT sqlc.arg(ascending)::boolean THEN o.occurred_at END DESC,
  CASE WHEN sqlc.arg(ascending)::boolean THEN o.id END ASC,
  CASE WHEN NOT sqlc.arg(ascending)::boolean THEN o.id END DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: GetExpensesByCategory :many
WITH expenses AS (
    SELECT category_id, sum(-amount_kopecks::numeric) AS amount
    FROM app.operations
    WHERE user_id = $1 AND month = $2 AND currency = 'RUB' AND amount_kopecks < 0
    GROUP BY category_id
)
SELECT category_id, amount::text AS amount, sum(amount) OVER ()::text AS total
FROM expenses
ORDER BY expenses.amount DESC, category_id NULLS LAST;

-- name: GetMonthlyExpense :one
-- У минимального bigint модуль уже не помещается в bigint, поэтому сначала приводим к numeric.
SELECT COALESCE(sum(-amount_kopecks::numeric), 0)::text AS amount_kopecks
FROM app.operations
WHERE user_id=$1 AND month=$2 AND currency='RUB' AND amount_kopecks < 0;
