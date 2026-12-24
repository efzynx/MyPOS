-- name: ListStockBalances :many
SELECT * FROM stock_balances WHERE website_id = $1 ORDER BY item_type, item_id;

-- name: GetStockBalance :one
SELECT * FROM stock_balances WHERE website_id = $1 AND item_type = $2 AND item_id = $3;

-- name: GetStockBalanceForUpdate :one
SELECT * FROM stock_balances WHERE website_id = $1 AND item_type = $2 AND item_id = $3 FOR UPDATE;

-- name: UpsertStockBalance :one
INSERT INTO stock_balances (website_id, item_type, item_id, quantity_milli, average_cost_minor)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (website_id, item_type, item_id) DO UPDATE
SET quantity_milli = EXCLUDED.quantity_milli, average_cost_minor = EXCLUDED.average_cost_minor, updated_at = now()
RETURNING *;

-- name: CreateStockMovement :one
INSERT INTO stock_movements (website_id, item_type, item_id, movement_type, quantity_delta_milli, balance_before_milli, balance_after_milli, unit_cost_minor, value_minor, source_type, source_id, batch_id, reason, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: ListStockMovements :many
SELECT * FROM stock_movements WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CountStockMovements :one
SELECT count(*) FROM stock_movements WHERE website_id = $1;

-- name: CreateStockBatch :one
INSERT INTO stock_batches (website_id, item_type, item_id, batch_code, expires_at, quantity_milli)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListExpiringBatches :many
SELECT * FROM stock_batches
WHERE website_id = $1 AND expires_at IS NOT NULL AND quantity_milli > 0
ORDER BY expires_at ASC LIMIT $2;

-- name: CreatePurchase :one
INSERT INTO purchases (website_id, supplier_id, number, status, expected_at, discount_minor, tax_minor, shipping_minor, subtotal_minor, total_minor, note, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: CreatePurchaseItem :one
INSERT INTO purchase_items (purchase_id, item_type, item_id, quantity_ordered_milli, unit_cost_minor)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListPurchases :many
SELECT * FROM purchases WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CountPurchases :one
SELECT count(*) FROM purchases WHERE website_id = $1;

-- name: GetPurchase :one
SELECT * FROM purchases WHERE id = $1 AND website_id = $2;

-- name: GetPurchaseForUpdate :one
SELECT * FROM purchases WHERE id = $1 AND website_id = $2 FOR UPDATE;

-- name: ListPurchaseItems :many
SELECT * FROM purchase_items WHERE purchase_id = $1 ORDER BY id;

-- name: ListPurchaseItemsForUpdate :many
SELECT * FROM purchase_items WHERE purchase_id = $1 ORDER BY id FOR UPDATE;

-- name: UpdatePurchaseItemReceived :exec
UPDATE purchase_items SET quantity_received_milli = $2 WHERE id = $1;

-- name: UpdatePurchaseTotals :exec
UPDATE purchases SET status = $2, received_value_minor = $3, paid_minor = $4, updated_at = now() WHERE id = $1;

-- name: GetPurchaseReceiptByKey :one
SELECT * FROM purchase_receipts WHERE website_id = $1 AND idempotency_key = $2;

-- name: CreatePurchaseReceipt :one
INSERT INTO purchase_receipts (website_id, purchase_id, idempotency_key, received_value_minor, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreatePurchasePayment :one
INSERT INTO purchase_payments (website_id, purchase_id, payment_method_id, amount_minor, note, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListPurchasePayments :many
SELECT * FROM purchase_payments WHERE purchase_id = $1 ORDER BY created_at DESC;

-- name: CreateJournalEntry :one
INSERT INTO journal_entries (website_id, source_type, source_id, memo, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: CreateJournalLine :exec
INSERT INTO journal_lines (journal_entry_id, account_code, account_name, debit_minor, credit_minor)
VALUES ($1, $2, $3, $4, $5);

-- name: ListJournalEntries :many
SELECT * FROM journal_entries WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListJournalLines :many
SELECT * FROM journal_lines WHERE journal_entry_id = ANY($1::uuid[]) ORDER BY journal_entry_id, account_code;

-- name: GetProductByID :one
SELECT * FROM products WHERE id = $1 AND website_id = $2;

-- name: GetRawMaterialByID :one
SELECT * FROM raw_materials WHERE id = $1 AND website_id = $2;

-- name: GetSupplierByID :one
SELECT * FROM suppliers WHERE id = $1 AND website_id = $2;
