-- name: GetOpenShift :one
SELECT s.*, u.name AS opened_by_name
FROM shifts s
JOIN users u ON u.id = s.opened_by
WHERE s.closed_at IS NULL;

-- name: GetOpenShiftForUpdate :one
SELECT * FROM shifts WHERE closed_at IS NULL FOR UPDATE;

-- name: GetShift :one
SELECT s.*, u.name AS opened_by_name, cu.name AS closed_by_name
FROM shifts s
JOIN users u ON u.id = s.opened_by
LEFT JOIN users cu ON cu.id = s.closed_by
WHERE s.id = $1;

-- name: OpenShift :one
INSERT INTO shifts (opened_by, opening_cash) VALUES ($1, $2) RETURNING *;

-- name: CloseShift :one
UPDATE shifts
SET closed_by = $2, closed_at = now(), expected_cash = $3, counted_cash = $4, note = $5
WHERE id = $1 AND closed_at IS NULL
RETURNING *;

-- name: ListShifts :many
SELECT s.*, u.name AS opened_by_name, cu.name AS closed_by_name, count(*) OVER () AS total_count
FROM shifts s
JOIN users u ON u.id = s.opened_by
LEFT JOIN users cu ON cu.id = s.closed_by
WHERE (sqlc.narg(user_id)::bigint IS NULL OR s.opened_by = sqlc.narg(user_id) OR s.closed_by = sqlc.narg(user_id))
ORDER BY s.opened_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: ShiftTotals :one
-- Money that went through the drawer (and the terminal) during a shift.
-- Cancelled sales are excluded: a cancelled sale counts as never having happened.
SELECT
    (SELECT count(*) FROM sales s WHERE s.shift_id = sqlc.arg(shift_id) AND s.status = 'completed')                         AS sales_count,
    (SELECT COALESCE(SUM(total), 0) FROM sales s WHERE s.shift_id = sqlc.arg(shift_id) AND s.status = 'completed')::bigint       AS sales_total,
    (SELECT COALESCE(SUM(cash_amount), 0) FROM sales s WHERE s.shift_id = sqlc.arg(shift_id) AND s.status = 'completed')::bigint AS cash_sales,
    (SELECT COALESCE(SUM(card_amount), 0) FROM sales s WHERE s.shift_id = sqlc.arg(shift_id) AND s.status = 'completed')::bigint AS card_sales,
    (SELECT COALESCE(SUM(debt_amount), 0) FROM sales s WHERE s.shift_id = sqlc.arg(shift_id) AND s.status = 'completed')::bigint AS debt_sales,
    (SELECT COALESCE(-SUM(amount), 0) FROM customer_ledger l
      WHERE l.shift_id = sqlc.arg(shift_id) AND l.type = 'payment' AND l.method = 'cash')::bigint                             AS cash_debt_payments,
    (SELECT COALESCE(-SUM(amount), 0) FROM customer_ledger l
      WHERE l.shift_id = sqlc.arg(shift_id) AND l.type = 'payment' AND l.method = 'card')::bigint                             AS card_debt_payments,
    (SELECT COALESCE(SUM(amount), 0) FROM cash_movements m WHERE m.shift_id = sqlc.arg(shift_id) AND m.type = 'in')::bigint      AS cash_in,
    (SELECT COALESCE(SUM(amount), 0) FROM cash_movements m WHERE m.shift_id = sqlc.arg(shift_id) AND m.type = 'out')::bigint     AS cash_out;

-- name: InsertCashMovement :one
INSERT INTO cash_movements (shift_id, user_id, type, amount, note) VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: ListCashMovements :many
SELECT m.*, u.name AS user_name
FROM cash_movements m
JOIN users u ON u.id = m.user_id
WHERE m.shift_id = $1
ORDER BY m.created_at DESC;

-- name: GetOpenShiftForShare :one
-- Sales take a share lock so the shift cannot close while a sale is being written.
SELECT * FROM shifts WHERE closed_at IS NULL FOR SHARE;
