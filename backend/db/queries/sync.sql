-- name: UpsertDevice :one
INSERT INTO devices (website_id, user_id, name, platform, client_device_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (website_id, client_device_id) DO UPDATE
SET name = EXCLUDED.name, platform = EXCLUDED.platform,
    user_id = EXCLUDED.user_id, last_seen_at = now()
RETURNING *;

-- name: ListDevices :many
SELECT * FROM devices WHERE website_id = $1 ORDER BY created_at DESC;

-- name: GetDevice :one
SELECT * FROM devices WHERE id = $1 AND website_id = $2;

-- name: RevokeDevice :one
UPDATE devices SET revoked_at = now()
WHERE id = $1 AND website_id = $2 AND revoked_at IS NULL
RETURNING *;

-- name: TouchDevice :exec
UPDATE devices SET last_seen_at = now() WHERE id = $1;

-- name: GetSyncOperation :one
SELECT * FROM sync_operations WHERE website_id = $1 AND client_operation_id = $2;

-- name: CreateSyncOperation :one
INSERT INTO sync_operations (website_id, device_id, user_id, client_operation_id, operation_type, payload, status, reason, result_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateSyncOperation :one
UPDATE sync_operations SET status = $2, reason = $3, result_id = $4, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListSyncOperations :many
SELECT * FROM sync_operations WHERE website_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: GetSyncOperationByID :one
SELECT * FROM sync_operations WHERE id = $1 AND website_id = $2;
