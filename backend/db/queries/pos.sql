-- name: NextDocumentSequence :one
INSERT INTO document_sequences (website_id, document_type, period, last_value)
VALUES ($1, $2, $3, 1)
ON CONFLICT (website_id, document_type, period) DO UPDATE
SET last_value = document_sequences.last_value + 1
RETURNING last_value;

-- name: CreateShift :one
INSERT INTO shifts (website_id, user_id, opening_cash_minor)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetOpenShift :one
SELECT * FROM shifts WHERE website_id = $1 AND user_id = $2 AND status = 'open';

-- name: GetShift :one
SELECT * FROM shifts WHERE id = $1 AND website_id = $2;

-- name: GetShiftForUpdate :one
SELECT * FROM shifts WHERE id = $1 AND website_id = $2 FOR UPDATE;

-- name: ListShifts :many
SELECT * FROM shifts WHERE website_id = $1 ORDER BY opened_at DESC LIMIT $2 OFFSET $3;

-- name: CloseShift :one
UPDATE shifts
SET status = 'closed', counted_cash_minor = $2, expected_cash_minor = $3,
    variance_minor = $4, note = $5, closed_at = now()
WHERE id = $1
RETURNING *;

-- name: CreateShiftCashMovement :one
INSERT INTO shift_cash_movements (shift_id, movement_type, amount_minor, reason, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ShiftCashTotals :one
SELECT
    COALESCE(SUM(amount_minor) FILTER (WHERE movement_type = 'cash_in'), 0)::bigint AS cash_in_minor,
    COALESCE(SUM(amount_minor) FILTER (WHERE movement_type = 'cash_out'), 0)::bigint AS cash_out_minor
FROM shift_cash_movements WHERE shift_id = $1;

-- name: ShiftSalesTotals :one
SELECT
    COALESCE(SUM(p.amount_minor) FILTER (WHERE p.kind = 'cash'), 0)::bigint AS cash_sales_minor,
    COALESCE(SUM(p.amount_minor) FILTER (WHERE p.kind <> 'cash'), 0)::bigint AS non_cash_sales_minor
FROM sale_payments p
JOIN sales s ON s.id = p.sale_id
WHERE s.shift_id = $1 AND s.status <> 'voided';

-- name: ShiftRefundTotal :one
SELECT COALESCE(SUM(refund_minor), 0)::bigint AS cash_refunds_minor
FROM sale_returns WHERE shift_id = $1 AND refund_kind = 'cash';

-- name: CreateSale :one
INSERT INTO sales (website_id, shift_id, cashier_id, customer_name, number, status, idempotency_key, subtotal_minor, discount_minor, tax_minor, service_charge_minor, rounding_minor, total_minor, cogs_minor, brand_name, receipt_header, receipt_footer)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: CreateSaleItem :one
INSERT INTO sale_items (sale_id, product_id, product_name, sku, quantity_milli, unit_price_minor, unit_cost_minor, line_total_minor)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: CreateSalePayment :one
INSERT INTO sale_payments (sale_id, website_id, payment_method_id, kind, amount_minor, tendered_minor, change_minor, reference)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetSaleByIdempotencyKey :one
SELECT * FROM sales WHERE website_id = $1 AND idempotency_key = $2;

-- name: GetSale :one
SELECT * FROM sales WHERE id = $1 AND website_id = $2;

-- name: GetSaleForUpdate :one
SELECT * FROM sales WHERE id = $1 AND website_id = $2 FOR UPDATE;

-- name: ListSales :many
SELECT * FROM sales WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CountSales :one
SELECT count(*) FROM sales WHERE website_id = $1;

-- name: ListSaleItems :many
SELECT * FROM sale_items WHERE sale_id = $1 ORDER BY id;

-- name: ListSaleItemsForUpdate :many
SELECT * FROM sale_items WHERE sale_id = $1 ORDER BY id FOR UPDATE;

-- name: ListSalePayments :many
SELECT * FROM sale_payments WHERE sale_id = $1 ORDER BY created_at;

-- name: UpdateSaleStatus :exec
UPDATE sales SET status = $2, void_reason = $3 WHERE id = $1;

-- name: UpdateSaleItemReturned :exec
UPDATE sale_items SET returned_quantity_milli = $2 WHERE id = $1;

-- name: CreateSaleReturn :one
INSERT INTO sale_returns (website_id, sale_id, shift_id, refund_kind, refund_minor, reason, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: CreateSaleReturnItem :exec
INSERT INTO sale_return_items (sale_return_id, sale_item_id, quantity_milli, refund_minor)
VALUES ($1, $2, $3, $4);

-- name: GetPaymentMethodByID :one
SELECT * FROM payment_methods WHERE id = $1 AND website_id = $2;

-- name: SalesSummaryTotals :one
SELECT
    count(*)::bigint AS sales_count,
    COALESCE(SUM(total_minor), 0)::bigint AS total_minor,
    COALESCE(SUM(discount_minor), 0)::bigint AS discount_minor,
    COALESCE(SUM(tax_minor), 0)::bigint AS tax_minor,
    COALESCE(SUM(cogs_minor), 0)::bigint AS cogs_minor
FROM sales WHERE website_id = $1 AND status <> 'voided';

-- name: SalesByKind :many
SELECT p.kind, COALESCE(SUM(p.amount_minor), 0)::bigint AS total_minor
FROM sale_payments p
JOIN sales s ON s.id = p.sale_id
WHERE s.website_id = $1 AND s.status <> 'voided'
GROUP BY p.kind;

-- name: CountOpenShifts :one
SELECT count(*) FROM shifts WHERE website_id = $1 AND status = 'open';
