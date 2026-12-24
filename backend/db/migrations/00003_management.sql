-- +goose Up
ALTER TABLE users ADD COLUMN phone text NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN locale text NOT NULL DEFAULT 'en' CHECK (locale IN ('en', 'id'));

CREATE TABLE website_settings (
    website_id uuid PRIMARY KEY REFERENCES websites(id) ON DELETE CASCADE,
    tax_enabled boolean NOT NULL DEFAULT false,
    tax_rate_bps integer NOT NULL DEFAULT 1100 CHECK (tax_rate_bps BETWEEN 0 AND 10000),
    service_charge_enabled boolean NOT NULL DEFAULT false,
    service_charge_bps integer NOT NULL DEFAULT 0 CHECK (service_charge_bps BETWEEN 0 AND 10000),
    rounding_minor bigint NOT NULL DEFAULT 0 CHECK (rounding_minor >= 0),
    allow_negative_stock boolean NOT NULL DEFAULT false,
    low_stock_threshold integer NOT NULL DEFAULT 5 CHECK (low_stock_threshold >= 0),
    require_shift boolean NOT NULL DEFAULT true,
    transaction_number_format text NOT NULL DEFAULT '{yyyy}{mm}{dd}-{seq:5}',
    receipt_copies integer NOT NULL DEFAULT 1 CHECK (receipt_copies BETWEEN 1 AND 5),
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO website_settings (website_id) SELECT id FROM websites;

INSERT INTO payment_methods (website_id, name, kind)
SELECT id, 'Cash', 'cash' FROM websites
ON CONFLICT (website_id, name) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS website_settings;
ALTER TABLE users DROP COLUMN IF EXISTS locale;
ALTER TABLE users DROP COLUMN IF EXISTS phone;
