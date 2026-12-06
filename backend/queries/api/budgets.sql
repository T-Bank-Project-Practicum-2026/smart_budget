-- name: GetBudget :one
SELECT planned_income_kopecks, mode FROM app.budgets
WHERE user_id = $1 AND month = $2;

-- name: SaveBudget :exec
INSERT INTO app.budgets(user_id, month, planned_income_kopecks, mode)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, month) DO UPDATE
SET planned_income_kopecks = EXCLUDED.planned_income_kopecks, mode = EXCLUDED.mode;

-- name: ListBudgetLimits :many
SELECT category_id, limit_kopecks, share_bps FROM app.budget_limits
WHERE user_id = $1 AND month = $2
ORDER BY category_id COLLATE "C";

-- name: DeleteBudgetLimits :exec
DELETE FROM app.budget_limits WHERE user_id = $1 AND month = $2;

-- name: InsertBudgetLimit :exec
INSERT INTO app.budget_limits(user_id, month, category_id, limit_kopecks, share_bps)
VALUES ($1, $2, $3, $4, $5);

-- name: ReachedBudgetThresholds :many
SELECT l.month, l.category_id, c.name, p.threshold
FROM app.budget_limits l
JOIN app.budget_expenses e USING (user_id, month, category_id)
JOIN app.categories c ON c.id = l.category_id
CROSS JOIN (SELECT 80::integer AS threshold UNION ALL SELECT 100::integer) AS p
WHERE l.user_id = $1 AND l.month = ANY(sqlc.arg(months)::date[])
  AND l.limit_kopecks > 0
  AND e.amount * 100 >= l.limit_kopecks::numeric * p.threshold
ORDER BY l.month, l.category_id, p.threshold;
