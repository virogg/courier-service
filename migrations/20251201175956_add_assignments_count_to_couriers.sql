-- +goose Up
-- +goose StatementBegin
ALTER TABLE couriers ADD COLUMN IF NOT EXISTS assignments_count INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_couriers_assignments_count ON couriers(assignments_count);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_couriers_assignments_count;
ALTER TABLE couriers DROP COLUMN IF EXISTS assignments_count;
-- +goose StatementEnd
