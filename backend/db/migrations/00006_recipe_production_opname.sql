-- +goose Up
ALTER TABLE stock_movements DROP CONSTRAINT stock_movements_movement_type_check;
ALTER TABLE stock_movements ADD CONSTRAINT stock_movements_movement_type_check
    CHECK (movement_type IN ('opening', 'purchase_receipt', 'adjustment', 'reversal', 'sale', 'sale_void', 'sale_return', 'production_consume', 'production_output', 'waste', 'opname'));

CREATE TABLE recipes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    version int NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'archived')),
    yield_milli bigint NOT NULL CHECK (yield_milli > 0),
    additional_cost_minor bigint NOT NULL DEFAULT 0 CHECK (additional_cost_minor >= 0),
    deduct_on_sale boolean NOT NULL DEFAULT false,
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, product_id, version)
);
CREATE UNIQUE INDEX recipes_one_active_per_product ON recipes (website_id, product_id) WHERE status = 'active';

CREATE TABLE recipe_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    recipe_id uuid NOT NULL REFERENCES recipes(id) ON DELETE CASCADE,
    raw_material_id uuid NOT NULL REFERENCES raw_materials(id),
    quantity_milli bigint NOT NULL CHECK (quantity_milli > 0)
);
CREATE INDEX recipe_items_recipe_idx ON recipe_items (recipe_id);

CREATE TABLE productions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    recipe_id uuid NOT NULL REFERENCES recipes(id),
    product_id uuid NOT NULL REFERENCES products(id),
    batches_milli bigint NOT NULL CHECK (batches_milli > 0),
    planned_yield_milli bigint NOT NULL,
    actual_yield_milli bigint NOT NULL CHECK (actual_yield_milli >= 0),
    waste_milli bigint NOT NULL DEFAULT 0 CHECK (waste_milli >= 0),
    ingredient_cost_minor bigint NOT NULL DEFAULT 0,
    additional_cost_minor bigint NOT NULL DEFAULT 0,
    waste_cost_minor bigint NOT NULL DEFAULT 0,
    unit_cost_minor bigint NOT NULL DEFAULT 0,
    idempotency_key text NOT NULL,
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, idempotency_key)
);
CREATE INDEX productions_website_idx ON productions (website_id, created_at DESC);

CREATE TABLE waste_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    quantity_milli bigint NOT NULL CHECK (quantity_milli > 0),
    value_minor bigint NOT NULL DEFAULT 0,
    reason text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE opname_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'counting' CHECK (status IN ('counting', 'submitted', 'approved', 'posted', 'cancelled')),
    note text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    approved_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    approved_at timestamptz,
    posted_at timestamptz
);
CREATE INDEX opname_sessions_website_idx ON opname_sessions (website_id, created_at DESC);

CREATE TABLE opname_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL REFERENCES opname_sessions(id) ON DELETE CASCADE,
    item_type text NOT NULL CHECK (item_type IN ('product', 'raw_material')),
    item_id uuid NOT NULL,
    system_quantity_milli bigint NOT NULL,
    counted_quantity_milli bigint,
    unit_cost_minor bigint NOT NULL DEFAULT 0,
    UNIQUE (session_id, item_type, item_id)
);
CREATE INDEX opname_items_session_idx ON opname_items (session_id);

-- +goose Down
DROP TABLE IF EXISTS opname_items;
DROP TABLE IF EXISTS opname_sessions;
DROP TABLE IF EXISTS waste_records;
DROP TABLE IF EXISTS productions;
DROP TABLE IF EXISTS recipe_items;
DROP TABLE IF EXISTS recipes;
ALTER TABLE stock_movements DROP CONSTRAINT stock_movements_movement_type_check;
ALTER TABLE stock_movements ADD CONSTRAINT stock_movements_movement_type_check
    CHECK (movement_type IN ('opening', 'purchase_receipt', 'adjustment', 'reversal', 'sale', 'sale_void', 'sale_return'));
