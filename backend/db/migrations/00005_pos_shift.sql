-- +goose Up
ALTER TABLE stock_movements DROP CONSTRAINT stock_movements_movement_type_check;
ALTER TABLE stock_movements ADD CONSTRAINT stock_movements_movement_type_check
    CHECK (movement_type IN ('opening', 'purchase_receipt', 'adjustment', 'reversal', 'sale', 'sale_void', 'sale_return'));

CREATE TABLE document_sequences (
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    document_type text NOT NULL,
    period text NOT NULL,
    last_value bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (website_id, document_type, period)
);

CREATE TABLE shifts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    opening_cash_minor bigint NOT NULL DEFAULT 0 CHECK (opening_cash_minor >= 0),
    counted_cash_minor bigint,
    expected_cash_minor bigint,
    variance_minor bigint,
    note text NOT NULL DEFAULT '',
    opened_at timestamptz NOT NULL DEFAULT now(),
    closed_at timestamptz
);
CREATE UNIQUE INDEX shifts_one_open_per_user ON shifts (website_id, user_id) WHERE status = 'open';
CREATE INDEX shifts_website_idx ON shifts (website_id, opened_at DESC);

CREATE TABLE shift_cash_movements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    shift_id uuid NOT NULL REFERENCES shifts(id) ON DELETE CASCADE,
    movement_type text NOT NULL CHECK (movement_type IN ('cash_in', 'cash_out')),
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    reason text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sales (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    shift_id uuid REFERENCES shifts(id) ON DELETE SET NULL,
    cashier_id uuid NOT NULL REFERENCES users(id),
    number text NOT NULL,
    status text NOT NULL DEFAULT 'completed' CHECK (status IN ('completed', 'voided', 'partially_returned', 'returned')),
    idempotency_key text NOT NULL,
    subtotal_minor bigint NOT NULL CHECK (subtotal_minor >= 0),
    discount_minor bigint NOT NULL DEFAULT 0 CHECK (discount_minor >= 0),
    tax_minor bigint NOT NULL DEFAULT 0 CHECK (tax_minor >= 0),
    service_charge_minor bigint NOT NULL DEFAULT 0 CHECK (service_charge_minor >= 0),
    rounding_minor bigint NOT NULL DEFAULT 0,
    total_minor bigint NOT NULL CHECK (total_minor >= 0),
    cogs_minor bigint NOT NULL DEFAULT 0 CHECK (cogs_minor >= 0),
    brand_name text NOT NULL DEFAULT '',
    receipt_header text NOT NULL DEFAULT '',
    receipt_footer text NOT NULL DEFAULT '',
    void_reason text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, number),
    UNIQUE (website_id, idempotency_key)
);
CREATE INDEX sales_website_created_idx ON sales (website_id, created_at DESC);
CREATE INDEX sales_shift_idx ON sales (shift_id);

CREATE TABLE sale_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id uuid NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id),
    product_name text NOT NULL,
    sku text NOT NULL DEFAULT '',
    quantity_milli bigint NOT NULL CHECK (quantity_milli > 0),
    returned_quantity_milli bigint NOT NULL DEFAULT 0 CHECK (returned_quantity_milli >= 0),
    unit_price_minor bigint NOT NULL CHECK (unit_price_minor >= 0),
    unit_cost_minor bigint NOT NULL DEFAULT 0 CHECK (unit_cost_minor >= 0),
    line_total_minor bigint NOT NULL CHECK (line_total_minor >= 0)
);
CREATE INDEX sale_items_sale_idx ON sale_items (sale_id);

CREATE TABLE sale_payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_id uuid NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    payment_method_id uuid REFERENCES payment_methods(id) ON DELETE SET NULL,
    kind text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    tendered_minor bigint NOT NULL DEFAULT 0 CHECK (tendered_minor >= 0),
    change_minor bigint NOT NULL DEFAULT 0 CHECK (change_minor >= 0),
    reference text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX sale_payments_reference_unique ON sale_payments (website_id, reference) WHERE reference <> '';

CREATE TABLE sale_returns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    sale_id uuid NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    shift_id uuid REFERENCES shifts(id) ON DELETE SET NULL,
    refund_kind text NOT NULL DEFAULT 'cash',
    refund_minor bigint NOT NULL CHECK (refund_minor >= 0),
    reason text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sale_return_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sale_return_id uuid NOT NULL REFERENCES sale_returns(id) ON DELETE CASCADE,
    sale_item_id uuid NOT NULL REFERENCES sale_items(id),
    quantity_milli bigint NOT NULL CHECK (quantity_milli > 0),
    refund_minor bigint NOT NULL CHECK (refund_minor >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS sale_return_items;
DROP TABLE IF EXISTS sale_returns;
DROP TABLE IF EXISTS sale_payments;
DROP TABLE IF EXISTS sale_items;
DROP TABLE IF EXISTS sales;
DROP TABLE IF EXISTS shift_cash_movements;
DROP TABLE IF EXISTS shifts;
DROP TABLE IF EXISTS document_sequences;
ALTER TABLE stock_movements DROP CONSTRAINT stock_movements_movement_type_check;
ALTER TABLE stock_movements ADD CONSTRAINT stock_movements_movement_type_check
    CHECK (movement_type IN ('opening', 'purchase_receipt', 'adjustment', 'reversal'));
