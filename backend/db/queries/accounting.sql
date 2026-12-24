-- name: CreateExpense :one
INSERT INTO expenses (website_id, category, account_code, amount_minor, note, expense_date, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListExpenses :many
SELECT * FROM expenses WHERE website_id = $1 ORDER BY expense_date DESC, created_at DESC LIMIT $2 OFFSET $3;

-- name: CreateReceivable :one
INSERT INTO receivables (website_id, sale_id, customer_name, amount_minor, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListReceivables :many
SELECT * FROM receivables WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: GetReceivableForUpdate :one
SELECT * FROM receivables WHERE id = $1 AND website_id = $2 FOR UPDATE;

-- name: AddReceivablePayment :exec
UPDATE receivables SET paid_minor = paid_minor + $2 WHERE id = $1;

-- name: CreateReceivablePayment :one
INSERT INTO receivable_payments (website_id, receivable_id, amount_minor, note, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpsertPeriodClose :one
INSERT INTO period_closes (website_id, period, closed_by)
VALUES ($1, $2, $3)
ON CONFLICT (website_id, period) DO UPDATE
SET closed_by = EXCLUDED.closed_by, closed_at = now(), reopened_at = NULL
RETURNING *;

-- name: ReopenPeriodClose :one
UPDATE period_closes SET reopened_at = now()
WHERE website_id = $1 AND period = $2 AND reopened_at IS NULL
RETURNING *;

-- name: ListPeriodCloses :many
SELECT * FROM period_closes WHERE website_id = $1 ORDER BY period DESC;

-- name: IsPeriodClosed :one
SELECT EXISTS (
    SELECT 1 FROM period_closes
    WHERE website_id = $1 AND period = $2 AND reopened_at IS NULL
) AS closed;

-- name: ListAllJournals :many
SELECT * FROM journal_entries WHERE website_id = $1 ORDER BY created_at ASC;

-- name: ListAllSales :many
SELECT * FROM sales WHERE website_id = $1 ORDER BY created_at ASC;
