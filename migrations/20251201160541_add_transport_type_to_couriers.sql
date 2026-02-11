-- +goose Up
-- +goose StatementBegin
ALTER TABLE couriers
ADD COLUMN IF NOT EXISTS transport_type TEXT NOT NULL DEFAULT 'on_foot';

CREATE INDEX IF NOT EXISTS idx_couriers_transport_type ON couriers(transport_type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_couriers_transport_type;
ALTER TABLE couriers DROP COLUMN IF EXISTS transport_type;
-- +goose StatementEnd
