-- name: GetWebsite :one
SELECT * FROM websites WHERE id = $1;

-- name: ListWebsitesForUser :many
SELECT w.* FROM websites w
JOIN website_memberships m ON m.website_id = w.id
WHERE m.user_id = $1 AND w.active
ORDER BY w.name;

-- name: GetMembership :one
SELECT * FROM website_memberships WHERE website_id = $1 AND user_id = $2;

-- name: GetBrandConfig :one
SELECT * FROM brand_configs WHERE website_id = $1;

-- name: ListCategories :many
SELECT * FROM categories WHERE website_id = $1 ORDER BY name LIMIT $2 OFFSET $3;

-- name: CreateCategory :one
INSERT INTO categories (website_id, name) VALUES ($1, $2) RETURNING *;

-- name: ListUnits :many
SELECT * FROM units WHERE website_id = $1 ORDER BY name LIMIT $2 OFFSET $3;

-- name: CreateUnit :one
INSERT INTO units (website_id, name, symbol) VALUES ($1, $2, $3) RETURNING *;

-- name: ListSuppliers :many
SELECT * FROM suppliers WHERE website_id = $1 ORDER BY name LIMIT $2 OFFSET $3;

-- name: CreateSupplier :one
INSERT INTO suppliers (website_id, name, phone, email) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListProducts :many
SELECT * FROM products WHERE website_id = $1 ORDER BY name LIMIT $2 OFFSET $3;

-- name: CreateProduct :one
INSERT INTO products (website_id, category_id, unit_id, sku, name, kind, price_minor, cost_minor, track_stock)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: ListRawMaterials :many
SELECT * FROM raw_materials WHERE website_id = $1 ORDER BY name LIMIT $2 OFFSET $3;

-- name: CreateRawMaterial :one
INSERT INTO raw_materials (website_id, unit_id, sku, name, cost_minor)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)
ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name, password_hash = EXCLUDED.password_hash, active = true, updated_at = now()
RETURNING *;

-- name: CreateWebsite :one
INSERT INTO websites (name, slug, currency, timezone, locale) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, currency = EXCLUDED.currency, timezone = EXCLUDED.timezone, locale = EXCLUDED.locale, active = true, updated_at = now()
RETURNING *;

-- name: UpsertBrandConfig :one
INSERT INTO brand_configs (website_id, name, initials, tagline, accent_color, address, phone, email, receipt_header, receipt_footer)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (website_id) DO UPDATE SET name = EXCLUDED.name, initials = EXCLUDED.initials, tagline = EXCLUDED.tagline, accent_color = EXCLUDED.accent_color, address = EXCLUDED.address, phone = EXCLUDED.phone, email = EXCLUDED.email, receipt_header = EXCLUDED.receipt_header, receipt_footer = EXCLUDED.receipt_footer, updated_at = now()
RETURNING *;

-- name: UpsertMembership :exec
INSERT INTO website_memberships (website_id, user_id, role) VALUES ($1, $2, $3)
ON CONFLICT (website_id, user_id) DO UPDATE SET role = EXCLUDED.role;

-- name: CreateAuthSession :one
INSERT INTO auth_sessions (user_id, refresh_token_hash, user_agent, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetAuthSessionByRefreshHash :one
SELECT * FROM auth_sessions WHERE refresh_token_hash = $1;

-- name: GetAuthSessionByPreviousRefreshHash :one
SELECT * FROM auth_sessions WHERE previous_refresh_token_hash = $1;

-- name: RotateAuthSession :one
UPDATE auth_sessions
SET previous_refresh_token_hash = refresh_token_hash, refresh_token_hash = $2, expires_at = $3, last_used_at = now()
WHERE id = $1 AND revoked_at IS NULL
RETURNING *;

-- name: RevokeAuthSessionByRefreshHash :execrows
UPDATE auth_sessions SET revoked_at = now()
WHERE refresh_token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAuthSession :execrows
UPDATE auth_sessions SET revoked_at = now()
WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL;

-- name: ListAuthSessionsForUser :many
SELECT * FROM auth_sessions
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > now()
ORDER BY created_at DESC;

-- name: CreateAuditLog :exec
INSERT INTO audit_logs (website_id, user_id, action, entity_type, entity_id, detail)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CountCategories :one
SELECT count(*) FROM categories WHERE website_id = $1;

-- name: CountUnits :one
SELECT count(*) FROM units WHERE website_id = $1;

-- name: CountSuppliers :one
SELECT count(*) FROM suppliers WHERE website_id = $1;

-- name: CountProducts :one
SELECT count(*) FROM products WHERE website_id = $1;

-- name: CountRawMaterials :one
SELECT count(*) FROM raw_materials WHERE website_id = $1;

-- name: UpsertCategory :one
INSERT INTO categories (website_id, name) VALUES ($1, $2)
ON CONFLICT (website_id, name) DO UPDATE SET name = EXCLUDED.name
RETURNING *;

-- name: UpsertUnit :one
INSERT INTO units (website_id, name, symbol) VALUES ($1, $2, $3)
ON CONFLICT (website_id, symbol) DO UPDATE SET name = EXCLUDED.name
RETURNING *;

-- name: UpsertProduct :one
INSERT INTO products (website_id, category_id, unit_id, sku, name, kind, price_minor, cost_minor, track_stock)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (website_id, sku) DO UPDATE SET category_id = EXCLUDED.category_id, unit_id = EXCLUDED.unit_id, name = EXCLUDED.name, kind = EXCLUDED.kind, price_minor = EXCLUDED.price_minor, cost_minor = EXCLUDED.cost_minor, track_stock = EXCLUDED.track_stock, active = true, updated_at = now()
RETURNING *;

-- name: UpsertRawMaterial :one
INSERT INTO raw_materials (website_id, unit_id, sku, name, cost_minor)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (website_id, sku) DO UPDATE SET unit_id = EXCLUDED.unit_id, name = EXCLUDED.name, cost_minor = EXCLUDED.cost_minor, active = true, updated_at = now()
RETURNING *;

-- name: GetAuthSessionByID :one
SELECT * FROM auth_sessions WHERE id = $1;
