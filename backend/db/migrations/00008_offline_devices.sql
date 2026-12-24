-- +goose Up
CREATE TABLE devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    name text NOT NULL,
    platform text NOT NULL DEFAULT 'web',
    client_device_id text NOT NULL,
    revoked_at timestamptz,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, client_device_id)
);

CREATE TABLE sync_operations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    website_id uuid NOT NULL REFERENCES websites(id) ON DELETE CASCADE,
    device_id uuid REFERENCES devices(id) ON DELETE SET NULL,
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    client_operation_id text NOT NULL,
    operation_type text NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL CHECK (status IN ('accepted', 'conflict', 'rejected', 'discarded')),
    reason text NOT NULL DEFAULT '',
    result_id text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (website_id, client_operation_id)
);
CREATE INDEX sync_operations_website_idx ON sync_operations (website_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS sync_operations;
DROP TABLE IF EXISTS devices;
