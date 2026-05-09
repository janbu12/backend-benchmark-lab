TRUNCATE TABLE products RESTART IDENTITY;

INSERT INTO products (name, category, price, stock)
SELECT
  'Product ' || gs,
  CASE
    WHEN gs % 5 = 0 THEN 'electronics'
    WHEN gs % 5 = 1 THEN 'fashion'
    WHEN gs % 5 = 2 THEN 'food'
    WHEN gs % 5 = 3 THEN 'books'
    ELSE 'other'
  END,
  (random() * 1000000)::INT,
  (random() * 100)::INT
FROM generate_series(1, 100000) gs;

CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);

ANALYZE products;
