-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE websites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    currency text NOT NULL DEFAULT 'IDR',
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    locale text NOT NULL DEFAULT 'en' CHECK (locale IN ('en', 'id')),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE brand_configs (
    website_id uuid PRIMARY KEY REFERENCES websites(id) ON DELETE CASCADE,
    name text NOT NULL,
    initials text NOT NULL DEFAULT '',
    tagline text NOT NULL DEFAULT '',
    accent_color text NOT NULL DEFAULT '#087f5b',
    address text NOT NULL DEFAULT '',
    phone text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    receipt_header text NOT NULL DEFAULT '',
    receipt_footer text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    email text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE website_memberships (
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('owner', 'warehouse_admin', 'cashier')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (website_id, user_id)
);

CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, name)
);

CREATE TABLE units (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    name text NOT NULL,
    symbol text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, symbol)
);

CREATE TABLE unit_conversions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    from_unit_id uuid NOT NULL REFERENCES units(id),
    to_unit_id uuid NOT NULL REFERENCES units(id),
    factor_numerator bigint NOT NULL CHECK (factor_numerator > 0),
    factor_denominator bigint NOT NULL CHECK (factor_denominator > 0),
    UNIQUE (website_id, from_unit_id, to_unit_id)
);

CREATE TABLE suppliers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    name text NOT NULL,
    phone text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    category_id uuid REFERENCES categories(id),
    unit_id uuid REFERENCES units(id),
    sku text NOT NULL,
    name text NOT NULL,
    kind text NOT NULL DEFAULT 'finished' CHECK (kind IN ('finished', 'processed')),
    price_minor bigint NOT NULL DEFAULT 0 CHECK (price_minor >= 0),
    cost_minor bigint NOT NULL DEFAULT 0 CHECK (cost_minor >= 0),
    track_stock boolean NOT NULL DEFAULT true,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, sku)
);

CREATE TABLE raw_materials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    unit_id uuid REFERENCES units(id),
    sku text NOT NULL,
    name text NOT NULL,
    cost_minor bigint NOT NULL DEFAULT 0 CHECK (cost_minor >= 0),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, sku)
);

CREATE TABLE payment_methods (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    name text NOT NULL,
    kind text NOT NULL DEFAULT 'cash',
    active boolean NOT NULL DEFAULT true,
    UNIQUE (website_id, name)
);

CREATE TABLE audit_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid REFERENCES websites(id) ON DELETE SET NULL,
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id text NOT NULL DEFAULT '',
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX categories_website_idx ON categories (website_id);
CREATE INDEX units_website_idx ON units (website_id);
CREATE INDEX suppliers_website_idx ON suppliers (website_id);
CREATE INDEX products_website_idx ON products (website_id);
CREATE INDEX raw_materials_website_idx ON raw_materials (website_id);
CREATE INDEX audit_logs_website_created_idx ON audit_logs (website_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS payment_methods;
DROP TABLE IF EXISTS raw_materials;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS suppliers;
DROP TABLE IF EXISTS unit_conversions;
DROP TABLE IF EXISTS units;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS website_memberships;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS brand_configs;
DROP TABLE IF EXISTS websites;
