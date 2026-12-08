-- name: ListCategories :many
SELECT c.id, c.name, c.created_at,
       (SELECT count(*) FROM products p WHERE p.category_id = c.id AND p.is_active) AS products_count
FROM categories c
ORDER BY lower(c.name);

-- name: GetCategoryByName :one
SELECT * FROM categories WHERE lower(name) = lower(sqlc.arg(name)::text);

-- name: CreateCategory :one
INSERT INTO categories (name) VALUES ($1) RETURNING *;

-- name: RenameCategory :one
UPDATE categories SET name = $2 WHERE id = $1 RETURNING *;

-- name: DeleteCategory :execrows
DELETE FROM categories WHERE id = $1;

-- name: ListProducts :many
-- Every word of q must appear in the name; a barcode matches exactly.
SELECT sqlc.embed(p), c.name AS category_name, count(*) OVER () AS total_count
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.is_active = sqlc.arg(active)::boolean
  AND (sqlc.narg(category_id)::bigint IS NULL OR p.category_id = sqlc.narg(category_id))
  AND (sqlc.arg(q)::text = ''
       OR p.barcode = sqlc.arg(q)
       OR NOT EXISTS (SELECT 1 FROM unnest(string_to_array(lower(sqlc.arg(q)), ' ')) AS w(word)
                      WHERE w.word <> '' AND strpos(lower(p.name), w.word) = 0))
  AND (NOT sqlc.arg(low_only)::boolean OR p.stock <= p.low_stock)
  AND (sqlc.narg(expiring_before)::date IS NULL
       OR (p.expiry_date IS NOT NULL AND p.expiry_date <= sqlc.narg(expiring_before)))
ORDER BY lower(p.name), p.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: SearchProducts :many
-- Checkout search: exact barcode first, then names starting with the query.
SELECT p.*
FROM products p
WHERE p.is_active
  AND (p.barcode = sqlc.arg(q)::text
       OR NOT EXISTS (SELECT 1 FROM unnest(string_to_array(lower(sqlc.arg(q)), ' ')) AS w(word)
                      WHERE w.word <> '' AND strpos(lower(p.name), w.word) = 0))
ORDER BY (p.barcode IS NOT NULL AND p.barcode = sqlc.arg(q)) DESC,
         starts_with(lower(p.name), lower(sqlc.arg(q))) DESC,
         lower(p.name)
LIMIT 20;

-- name: GetProduct :one
SELECT sqlc.embed(p), c.name AS category_name
FROM products p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.id = $1;

-- name: GetProductsByIDs :many
SELECT * FROM products WHERE id = ANY(sqlc.arg(ids)::bigint[]);

-- name: GetActiveProductByBarcode :one
SELECT * FROM products WHERE barcode = $1 AND is_active;

-- name: CreateProduct :one
INSERT INTO products (name, category_id, unit, barcode, cost_price, sell_price, low_stock, expiry_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET name = $2, category_id = $3, unit = $4, barcode = $5, cost_price = $6, sell_price = $7,
    low_stock = $8, expiry_date = $9, is_active = $10, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ChangeStock :one
UPDATE products SET stock = stock + sqlc.arg(delta)::numeric, updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING stock;

-- name: SetCostPrice :exec
UPDATE products SET cost_price = $2, updated_at = now() WHERE id = $1;

-- name: SetSellPrice :exec
UPDATE products SET sell_price = $2, updated_at = now() WHERE id = $1;

-- name: InsertStockMovement :exec
INSERT INTO stock_movements (product_id, type, quantity, stock_after, sale_id, receipt_id, user_id, note)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListStockMovements :many
SELECT m.*, u.name AS user_name
FROM stock_movements m
JOIN users u ON u.id = m.user_id
WHERE m.product_id = $1
ORDER BY m.created_at DESC, m.id DESC
LIMIT 100;

-- name: ProductCounts :one
SELECT count(*) FILTER (WHERE is_active)                          AS active,
       count(*) FILTER (WHERE is_active AND stock <= low_stock)   AS low,
       count(*) FILTER (WHERE is_active AND stock > 0 AND expiry_date IS NOT NULL
                          AND expiry_date <= sqlc.arg(expiring_before)::date) AS expiring
FROM products;

-- name: SetExpiryDate :exec
UPDATE products SET expiry_date = $2, updated_at = now() WHERE id = $1;
