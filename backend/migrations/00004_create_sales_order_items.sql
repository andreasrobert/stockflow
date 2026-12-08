-- +goose Up
CREATE TABLE
    sales_order_items (
        id SERIAL PRIMARY KEY,
        order_id INTEGER NOT NULL REFERENCES sales_orders (id),
        sku TEXT NOT NULL REFERENCES products (sku),
        qty INTEGER NOT NULL CHECK (qty > 0),
        unit_price INTEGER NOT NULL
    );

CREATE INDEX sales_order_items_order_id_index ON sales_order_items (order_id);
CREATE INDEX sales_order_items_sku_index ON sales_order_items (sku);

-- +goose Down
DROP TABLE sales_order_items;