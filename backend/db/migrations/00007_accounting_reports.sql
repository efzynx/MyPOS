-- +goose Up
ALTER TABLE sales ADD COLUMN customer_name text NOT NULL DEFAULT '';

CREATE TABLE expenses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    category text NOT NULL CHECK (category IN ('salary', 'rent', 'utilities', 'transport', 'other')),
    account_code text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    note text NOT NULL DEFAULT '',
    expense_date date NOT NULL DEFAULT CURRENT_DATE,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX expenses_website_idx ON expenses (website_id, expense_date DESC);

CREATE TABLE receivables (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    sale_id uuid REFERENCES sales(id) ON DELETE SET NULL,
    customer_name text NOT NULL DEFAULT '',
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    paid_minor bigint NOT NULL DEFAULT 0 CHECK (paid_minor >= 0),
    due_date date,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX receivables_website_idx ON receivables (website_id, created_at DESC);

CREATE TABLE receivable_payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    receivable_id uuid NOT NULL REFERENCES receivables(id) ON DELETE CASCADE,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE period_closes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    period text NOT NULL CHECK (period ~ '^[0-9]{4}-[0-9]{2}$'),
    closed_by uuid REFERENCES users(id) ON DELETE SET NULL,
    closed_at timestamptz NOT NULL DEFAULT now(),
    reopened_at timestamptz,
    UNIQUE (website_id, period)
);

-- +goose Down
DROP TABLE IF EXISTS period_closes;
DROP TABLE IF EXISTS receivable_payments;
DROP TABLE IF EXISTS receivables;
DROP TABLE IF EXISTS expenses;
ALTER TABLE sales DROP COLUMN IF EXISTS customer_name;
