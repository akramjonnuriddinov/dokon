-- name: ListCustomers :many
-- sort: 'amount' (biggest debt first), 'age' (oldest unpaid first) or 'name'.
SELECT c.id, c.name, c.phone, c.note, c.is_active, c.created_at,
       COALESCE(b.balance, 0)::bigint AS balance,
       b.debt_since, b.last_payment_at,
       count(*) OVER () AS total_count
FROM customers c
LEFT JOIN customer_balances b ON b.customer_id = c.id
WHERE c.is_active
  AND (NOT sqlc.arg(debtors_only)::boolean OR COALESCE(b.balance, 0) > 0)
  AND (sqlc.arg(q)::text = ''
       OR c.phone LIKE '%' || regexp_replace(sqlc.arg(q), '\D', '', 'g') || '%' AND regexp_replace(sqlc.arg(q), '\D', '', 'g') <> ''
       OR NOT EXISTS (SELECT 1 FROM unnest(string_to_array(lower(sqlc.arg(q)), ' ')) AS w(word)
                      WHERE w.word <> '' AND strpos(lower(c.name), w.word) = 0))
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'amount' THEN COALESCE(b.balance, 0) END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'age' THEN b.debt_since END ASC NULLS LAST,
    lower(c.name), c.id
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: GetCustomer :one
SELECT c.id, c.name, c.phone, c.note, c.is_active, c.created_at,
       COALESCE(b.balance, 0)::bigint AS balance,
       b.debt_since, b.last_payment_at
FROM customers c
LEFT JOIN customer_balances b ON b.customer_id = c.id
WHERE c.id = $1;

-- name: GetCustomerBalanceForUpdate :one
-- Locks the customer row so concurrent payments cannot both pay the same debt.
SELECT c.id, COALESCE((SELECT SUM(amount) FROM customer_ledger l WHERE l.customer_id = c.id), 0)::bigint AS balance
FROM customers c
WHERE c.id = $1
FOR UPDATE;

-- name: CreateCustomer :one
INSERT INTO customers (name, phone, note) VALUES ($1, $2, $3) RETURNING *;

-- name: UpdateCustomer :one
UPDATE customers SET name = $2, phone = $3, note = $4, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ArchiveCustomer :exec
UPDATE customers SET is_active = false, updated_at = now() WHERE id = $1;

-- name: InsertLedgerEntry :one
INSERT INTO customer_ledger (customer_id, type, amount, method, sale_id, shift_id, user_id, note)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListLedger :many
-- Newest first, with the balance after each entry.
SELECT l.*, u.name AS user_name,
       SUM(l.amount) OVER (ORDER BY l.created_at, l.id)::bigint AS balance_after
FROM customer_ledger l
JOIN users u ON u.id = l.user_id
WHERE l.customer_id = $1
ORDER BY l.created_at DESC, l.id DESC;

-- name: DebtTotals :one
SELECT COALESCE(SUM(balance) FILTER (WHERE balance > 0), 0)::bigint AS total,
       count(*) FILTER (WHERE balance > 0)                         AS debtors
FROM customer_balances b
JOIN customers c ON c.id = b.customer_id
WHERE c.is_active;
