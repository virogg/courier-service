-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_couriers_status_assignments_id ON couriers(status, assignments_count, id);
CREATE INDEX IF NOT EXISTS idx_delivery_deadline ON delivery(deadline);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_couriers_status_assignments_id;
DROP INDEX IF EXISTS idx_delivery_deadline;
-- +goose StatementEnd
