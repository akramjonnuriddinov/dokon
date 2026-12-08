-- name: GetSaleIDByClientUID :one
SELECT id FROM sales WHERE client_uid = $1;

-- name: InsertSale :one
INSERT INTO sales (client_uid, shift_id, user_id, customer_id, total, cash_amount, card_amount, debt_amount)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: InsertSaleItem :exec
INSERT INTO sale_items (sale_id, product_id, name, unit, quantity, price, cost_price, total)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetSale :one
SELECT s.*, u.name AS user_name, cu.name AS customer_name, cb.name AS cancelled_by_name
FROM sales s
JOIN users u ON u.id = s.user_id
LEFT JOIN customers cu ON cu.id = s.customer_id
LEFT JOIN users cb ON cb.id = s.cancelled_by
WHERE s.id = $1;

-- name: GetSaleForUpdate :one
SELECT * FROM sales WHERE id = $1 FOR UPDATE;

-- name: ListSaleItems :many
SELECT * FROM sale_items WHERE sale_id = $1 ORDER BY id;

-- name: ListSales :many
SELECT s.id, s.shift_id, s.user_id, s.customer_id, s.total, s.cash_amount, s.card_amount, s.debt_amount,
       s.status, s.cancel_reason, s.created_at,
       u.name AS user_name, cu.name AS customer_name,
       (SELECT count(*) FROM sale_items i WHERE i.sale_id = s.id) AS items_count,
       count(*) OVER () AS total_count
FROM sales s
JOIN users u ON u.id = s.user_id
LEFT JOIN customers cu ON cu.id = s.customer_id
WHERE s.created_at >= sqlc.arg(from_time)::timestamptz
  AND s.created_at < sqlc.arg(to_time)::timestamptz
  AND (sqlc.narg(status)::text IS NULL OR s.status = sqlc.narg(status))
  AND (sqlc.narg(shift_id)::bigint IS NULL OR s.shift_id = sqlc.narg(shift_id))
  AND (sqlc.narg(user_id)::bigint IS NULL OR s.user_id = sqlc.narg(user_id))
  AND (sqlc.narg(payment)::text IS NULL
       OR (sqlc.narg(payment) = 'cash' AND s.cash_amount > 0)
       OR (sqlc.narg(payment) = 'card' AND s.card_amount > 0)
       OR (sqlc.narg(payment) = 'debt' AND s.debt_amount > 0))
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CancelSale :exec
UPDATE sales
SET status = 'cancelled', cancel_reason = $2, cancelled_by = $3, cancelled_at = now()
WHERE id = $1 AND status = 'completed';
