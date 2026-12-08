-- name: InsertReceipt :one
INSERT INTO receipts (supplier, note, total_cost, user_id) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: InsertReceiptItem :exec
INSERT INTO receipt_items (receipt_id, product_id, quantity, cost_price, total) VALUES ($1, $2, $3, $4, $5);

-- name: ListReceipts :many
SELECT r.*, u.name AS user_name,
       (SELECT count(*) FROM receipt_items i WHERE i.receipt_id = r.id) AS items_count,
       count(*) OVER () AS total_count
FROM receipts r
JOIN users u ON u.id = r.user_id
ORDER BY r.created_at DESC, r.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: GetReceipt :one
SELECT r.*, u.name AS user_name
FROM receipts r
JOIN users u ON u.id = r.user_id
WHERE r.id = $1;

-- name: ListReceiptItems :many
SELECT i.*, p.name AS product_name, p.unit
FROM receipt_items i
JOIN products p ON p.id = i.product_id
WHERE i.receipt_id = $1
ORDER BY i.id;

-- name: ListSuppliers :many
SELECT supplier FROM receipts
WHERE supplier <> ''
GROUP BY supplier
ORDER BY max(created_at) DESC
LIMIT 50;

-- name: SetReceiptTotal :exec
UPDATE receipts SET total_cost = $2 WHERE id = $1;
