-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS couriers (
                          id          BIGSERIAL PRIMARY KEY,
                          name        TEXT NOT NULL,
                          phone       TEXT NOT NULL UNIQUE,
                          status      TEXT NOT NULL,
                          created_at  TIMESTAMP DEFAULT now(),
                          updated_at  TIMESTAMP DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_couriers_phone ON couriers(phone);
CREATE INDEX IF NOT EXISTS idx_couriers_status ON couriers(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS couriers;
-- +goose StatementEnd
