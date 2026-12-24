-- +goose Up
CREATE TABLE stock_balances (
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    quantity_milli bigint NOT NULL DEFAULT 0,
    average_cost_minor bigint NOT NULL DEFAULT 0 CHECK (average_cost_minor >= 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (website_id, item_type, item_id)
);

CREATE TABLE stock_batches (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    batch_code text NOT NULL DEFAULT '',
    expires_at date,
    quantity_milli bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_batches_expiry_idx ON stock_batches (website_id, expires_at) WHERE expires_at IS NOT NULL;

CREATE TABLE stock_movements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    movement_type text NOT NULL CHECK (movement_type IN ('opening', 'purchase_receipt', 'adjustment', 'reversal')),
    quantity_delta_milli bigint NOT NULL,
    balance_before_milli bigint NOT NULL,
    balance_after_milli bigint NOT NULL,
    unit_cost_minor bigint NOT NULL DEFAULT 0,
    value_minor bigint NOT NULL DEFAULT 0,
    source_type text NOT NULL DEFAULT '',
    source_id text NOT NULL DEFAULT '',
    batch_id uuid REFERENCES stock_batches(id) ON DELETE SET NULL,
    reason text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX stock_movements_item_idx ON stock_movements (website_id, item_type, item_id, created_at DESC);
CREATE INDEX stock_movements_created_idx ON stock_movements (website_id, created_at DESC);

CREATE TABLE purchases (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    supplier_id uuid NOT NULL REFERENCES suppliers(id),
    number text NOT NULL,
    status text NOT NULL DEFAULT 'ordered' CHECK (status IN ('draft', 'ordered', 'partially_received', 'received', 'cancelled')),
    ordered_at timestamptz NOT NULL DEFAULT now(),
    expected_at timestamptz,
    discount_minor bigint NOT NULL DEFAULT 0 CHECK (discount_minor >= 0),
    tax_minor bigint NOT NULL DEFAULT 0 CHECK (tax_minor >= 0),
    shipping_minor bigint NOT NULL DEFAULT 0 CHECK (shipping_minor >= 0),
    subtotal_minor bigint NOT NULL DEFAULT 0 CHECK (subtotal_minor >= 0),
    total_minor bigint NOT NULL DEFAULT 0 CHECK (total_minor >= 0),
    received_value_minor bigint NOT NULL DEFAULT 0 CHECK (received_value_minor >= 0),
    paid_minor bigint NOT NULL DEFAULT 0 CHECK (paid_minor >= 0),
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, number)
);
CREATE INDEX purchases_website_status_idx ON purchases (website_id, status, created_at DESC);

CREATE TABLE purchase_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    purchase_id uuid NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    quantity_ordered_milli bigint NOT NULL CHECK (quantity_ordered_milli > 0),
    quantity_received_milli bigint NOT NULL DEFAULT 0 CHECK (quantity_received_milli >= 0),
    unit_cost_minor bigint NOT NULL CHECK (unit_cost_minor >= 0)
);
CREATE INDEX purchase_items_purchase_idx ON purchase_items (purchase_id);

CREATE TABLE purchase_receipts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    purchase_id uuid NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
    idempotency_key text NOT NULL,
    received_value_minor bigint NOT NULL DEFAULT 0,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, idempotency_key)
);

CREATE TABLE purchase_payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    purchase_id uuid NOT NULL REFERENCES purchases(id) ON DELETE CASCADE,
    payment_method_id uuid REFERENCES payment_methods(id) ON DELETE SET NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE journal_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    source_type text NOT NULL,
    source_id text NOT NULL,
    memo text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX journal_entries_website_idx ON journal_entries (website_id, created_at DESC);

CREATE TABLE journal_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    journal_entry_id uuid NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    account_code text NOT NULL,
    account_name text NOT NULL,
    debit_minor bigint NOT NULL DEFAULT 0 CHECK (debit_minor >= 0),
    credit_minor bigint NOT NULL DEFAULT 0 CHECK (credit_minor >= 0)
);
CREATE INDEX journal_lines_entry_idx ON journal_lines (journal_entry_id);

-- +goose Down
DROP TABLE IF EXISTS journal_lines;
DROP TABLE IF EXISTS journal_entries;
DROP TABLE IF EXISTS purchase_payments;
DROP TABLE IF EXISTS purchase_receipts;
DROP TABLE IF EXISTS purchase_items;
DROP TABLE IF EXISTS purchases;
DROP TABLE IF EXISTS stock_movements;
DROP TABLE IF EXISTS stock_batches;
DROP TABLE IF EXISTS stock_balances;
