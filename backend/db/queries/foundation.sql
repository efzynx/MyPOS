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
