-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS delivery (
                                        id                  BIGSERIAL PRIMARY KEY,
                                        courier_id          BIGINT NOT NULL,
                                        order_id            VARCHAR(255) NOT NULL,
                                        assigned_at         TIMESTAMP NOT NULL DEFAULT NOW(),
                                        deadline            TIMESTAMP NOT NULL,
                                        CONSTRAINT fk_delivery_courier FOREIGN KEY (courier_id) REFERENCES couriers(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_delivery_courier_id ON delivery(courier_id);
CREATE INDEX IF NOT EXISTS idx_delivery_order_id ON delivery(order_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_delivery_order_id_unique ON delivery(order_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS delivery;
-- +goose StatementEnd
