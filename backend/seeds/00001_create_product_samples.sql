-- +goose Up
INSERT INTO
    products (sku, name, price, stock, is_active)
VALUES
    ('SKU-001', 'Wireless Mouse', 300000, 50, TRUE),
    ('SKU-002', 'Wired Mouse', 250000, 50, TRUE),
    ('SKU-003', '1M USB-C Cable', 70000, 50, TRUE),
    ('SKU-004', '2M USB-C Cable', 110000, 50, TRUE),
    ('SKU-005', 'Mechanical Keyboard', 800000, 15, TRUE),
    ('SKU-006', 'Mouse Pad', 100000, 30, TRUE),
    ('SKU-007', 'Earbuds', 900000, 30, TRUE),
    ('SKU-008', 'Wireless Headset', 1000000, 20, TRUE),
    ('SKU-009', '1080p Webcam', 350000, 25, TRUE),
    ('SKU-010', '720p Webcam', 250000, 25, TRUE),
    ('SKU-011', 'Console A Controller', 220000, 30, TRUE),
    ('SKU-012', 'Console B Controller', 270000, 30, TRUE),
    ('SKU-013', 'Phone Stand', 250000, 25, TRUE),
    ('SKU-014', 'Laptop Stand', 50000, 40, TRUE) ON CONFLICT (sku) DO NOTHING;

-- +goose Down
DELETE FROM products
WHERE
    sku IN (
        'SKU-001', 'SKU-002', 'SKU-003', 'SKU-004', 'SKU-005',
        'SKU-006', 'SKU-007', 'SKU-008', 'SKU-009', 'SKU-010',
        'SKU-011', 'SKU-012', 'SKU-013', 'SKU-014'
    );
