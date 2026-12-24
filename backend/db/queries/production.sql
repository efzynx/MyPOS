-- name: NextRecipeVersion :one
SELECT COALESCE(MAX(version), 0)::int + 1 AS next_version FROM recipes WHERE website_id = $1 AND product_id = $2;

-- name: CreateRecipe :one
INSERT INTO recipes (website_id, product_id, version, status, yield_milli, additional_cost_minor, deduct_on_sale, note, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: CreateRecipeItem :one
INSERT INTO recipe_items (recipe_id, raw_material_id, quantity_milli)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListRecipes :many
SELECT * FROM recipes WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: GetRecipe :one
SELECT * FROM recipes WHERE id = $1 AND website_id = $2;

-- name: ListRecipeItems :many
SELECT * FROM recipe_items WHERE recipe_id = $1 ORDER BY id;

-- name: ArchiveActiveRecipes :exec
UPDATE recipes SET status = 'archived' WHERE website_id = $1 AND product_id = $2 AND status = 'active';

-- name: UpdateRecipeStatus :exec
UPDATE recipes SET status = $2 WHERE id = $1;

-- name: GetActiveRecipeForProduct :one
SELECT * FROM recipes WHERE website_id = $1 AND product_id = $2 AND status = 'active';

-- name: CreateProduction :one
INSERT INTO productions (website_id, recipe_id, product_id, batches_milli, planned_yield_milli, actual_yield_milli, waste_milli, ingredient_cost_minor, additional_cost_minor, waste_cost_minor, unit_cost_minor, idempotency_key, note, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetProductionByIdempotencyKey :one
SELECT * FROM productions WHERE website_id = $1 AND idempotency_key = $2;

-- name: ListProductions :many
SELECT * FROM productions WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CreateWasteRecord :one
INSERT INTO waste_records (website_id, item_type, item_id, quantity_milli, value_minor, reason, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListWasteRecords :many
SELECT * FROM waste_records WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: CreateOpnameSession :one
INSERT INTO opname_sessions (website_id, note, created_by)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateOpnameItem :one
INSERT INTO opname_items (session_id, item_type, item_id, system_quantity_milli, unit_cost_minor)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListOpnameSessions :many
SELECT * FROM opname_sessions WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: GetOpnameSession :one
SELECT * FROM opname_sessions WHERE id = $1 AND website_id = $2;

-- name: GetOpnameSessionForUpdate :one
SELECT * FROM opname_sessions WHERE id = $1 AND website_id = $2 FOR UPDATE;

-- name: ListOpnameItems :many
SELECT * FROM opname_items WHERE session_id = $1 ORDER BY item_type, item_id;

-- name: UpdateOpnameCount :exec
UPDATE opname_items SET counted_quantity_milli = $3 WHERE session_id = $1 AND id = $2;

-- name: UpdateOpnameSessionStatus :exec
UPDATE opname_sessions
SET status = $2,
    submitted_at = CASE WHEN $2 = 'submitted' THEN now() ELSE submitted_at END,
    approved_at = CASE WHEN $2 = 'approved' THEN now() ELSE approved_at END,
    posted_at = CASE WHEN $2 = 'posted' THEN now() ELSE posted_at END,
    approved_by = CASE WHEN $2 = 'approved' THEN $3 ELSE approved_by END
WHERE id = $1;
