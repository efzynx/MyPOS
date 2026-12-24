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

-- name: UpdateWebsite :one
UPDATE websites SET name = $2, currency = $3, timezone = $4, locale = $5, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetWebsiteSettings :one
SELECT * FROM website_settings WHERE website_id = $1;

-- name: UpsertWebsiteSettings :one
INSERT INTO website_settings (website_id, tax_enabled, tax_rate_bps, service_charge_enabled, service_charge_bps, rounding_minor, allow_negative_stock, low_stock_threshold, require_shift, transaction_number_format, receipt_copies)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (website_id) DO UPDATE SET tax_enabled = EXCLUDED.tax_enabled, tax_rate_bps = EXCLUDED.tax_rate_bps, service_charge_enabled = EXCLUDED.service_charge_enabled, service_charge_bps = EXCLUDED.service_charge_bps, rounding_minor = EXCLUDED.rounding_minor, allow_negative_stock = EXCLUDED.allow_negative_stock, low_stock_threshold = EXCLUDED.low_stock_threshold, require_shift = EXCLUDED.require_shift, transaction_number_format = EXCLUDED.transaction_number_format, receipt_copies = EXCLUDED.receipt_copies, updated_at = now()
RETURNING *;

-- name: ListWebsiteUsers :many
SELECT u.id, u.name, u.email, u.phone, u.locale, u.active, m.role
FROM website_memberships m
JOIN users u ON u.id = m.user_id
WHERE m.website_id = $1
ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'warehouse_admin' THEN 1 ELSE 2 END, u.name;

-- name: CountWebsiteOwners :one
SELECT count(*) FROM website_memberships m
JOIN users u ON u.id = m.user_id
WHERE m.website_id = $1 AND m.role = 'owner' AND u.active = true;

-- name: UpdateMembershipRole :execrows
UPDATE website_memberships SET role = $3 WHERE website_id = $1 AND user_id = $2;

-- name: DeleteMembership :execrows
DELETE FROM website_memberships WHERE website_id = $1 AND user_id = $2;

-- name: CreateManagedUser :one
INSERT INTO users (name, email, phone, locale, password_hash) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE users SET name = $2, phone = $3, locale = $4, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateUserActive :execrows
UPDATE users SET active = $2, updated_at = now() WHERE id = $1;

-- name: UpdateUserPassword :execrows
UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: RevokeUserSessionsExcept :execrows
UPDATE auth_sessions SET revoked_at = now()
WHERE user_id = $1 AND id <> $2 AND revoked_at IS NULL;

-- name: RevokeUserSessions :execrows
UPDATE auth_sessions SET revoked_at = now()
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: ListPaymentMethods :many
SELECT * FROM payment_methods WHERE website_id = $1 ORDER BY name;

-- name: CreatePaymentMethod :one
INSERT INTO payment_methods (website_id, name, kind, active) VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdatePaymentMethod :one
UPDATE payment_methods SET name = $3, kind = $4, active = $5
WHERE id = $1 AND website_id = $2
RETURNING *;

-- name: UpsertPaymentMethod :one
INSERT INTO payment_methods (website_id, name, kind) VALUES ($1, $2, $3)
ON CONFLICT (website_id, name) DO UPDATE SET kind = EXCLUDED.kind, active = true
RETURNING *;

-- name: CreateNewWebsite :one
INSERT INTO websites (name, slug, currency, timezone, locale) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: SetWebsiteActive :one
UPDATE websites SET active = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ListAuditLogs :many
SELECT * FROM audit_logs WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;
