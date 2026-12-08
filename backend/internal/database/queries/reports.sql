-- name: SalesSummary :one
SELECT count(*) FILTER (WHERE status = 'completed')                                        AS sales_count,
       count(*) FILTER (WHERE status = 'cancelled')                                        AS cancelled_count,
       COALESCE(SUM(total) FILTER (WHERE status = 'completed'), 0)::bigint                 AS revenue,
       COALESCE(SUM(cash_amount) FILTER (WHERE status = 'completed'), 0)::bigint           AS cash,
       COALESCE(SUM(card_amount) FILTER (WHERE status = 'completed'), 0)::bigint           AS card,
       COALESCE(SUM(debt_amount) FILTER (WHERE status = 'completed'), 0)::bigint           AS debt
FROM sales
WHERE created_at >= sqlc.arg(from_time)::timestamptz AND created_at < sqlc.arg(to_time)::timestamptz;

-- name: SalesCost :one
SELECT COALESCE(SUM(round(i.cost_price * i.quantity)), 0)::bigint AS cost
FROM sale_items i
JOIN sales s ON s.id = i.sale_id
WHERE s.status = 'completed'
  AND s.created_at >= sqlc.arg(from_time)::timestamptz AND s.created_at < sqlc.arg(to_time)::timestamptz;

-- name: DebtFlow :one
SELECT COALESCE(-SUM(amount) FILTER (WHERE type = 'payment' AND method = 'cash'), 0)::bigint AS paid_cash,
       COALESCE(-SUM(amount) FILTER (WHERE type = 'payment' AND method = 'card'), 0)::bigint AS paid_card,
       COALESCE(-SUM(amount) FILTER (WHERE type = 'writeoff'), 0)::bigint                    AS written_off
FROM customer_ledger
WHERE created_at >= sqlc.arg(from_time)::timestamptz AND created_at < sqlc.arg(to_time)::timestamptz;

-- name: DailySales :many
SELECT (s.created_at AT TIME ZONE sqlc.arg(tz)::text)::date AS day,
       count(*)                                         AS sales_count,
       SUM(s.total)::bigint                             AS revenue,
       (SUM(s.total) - COALESCE(SUM((SELECT SUM(round(i.cost_price * i.quantity)) FROM sale_items i WHERE i.sale_id = s.id)), 0))::bigint AS profit
FROM sales s
WHERE s.status = 'completed'
  AND s.created_at >= sqlc.arg(from_time)::timestamptz AND s.created_at < sqlc.arg(to_time)::timestamptz
GROUP BY 1
ORDER BY 1;

-- name: TopProducts :many
SELECT i.product_id, p.name, p.unit,
       SUM(i.quantity)::numeric                                         AS quantity,
       SUM(i.total)::bigint                                             AS revenue,
       (SUM(i.total) - SUM(round(i.cost_price * i.quantity)))::bigint   AS profit
FROM sale_items i
JOIN sales s ON s.id = i.sale_id
JOIN products p ON p.id = i.product_id
WHERE s.status = 'completed'
  AND s.created_at >= sqlc.arg(from_time)::timestamptz AND s.created_at < sqlc.arg(to_time)::timestamptz
GROUP BY i.product_id, p.name, p.unit
ORDER BY revenue DESC
LIMIT sqlc.arg(lim);

-- name: SlowProducts :many
-- In stock, but not sold since `since` (products added after `since` are too new to judge).
WITH last_sales AS (
    SELECT i.product_id, MAX(s.created_at)::timestamptz AS last_sold_at
    FROM sale_items i
    JOIN sales s ON s.id = i.sale_id
    WHERE s.status = 'completed'
    GROUP BY i.product_id
)
SELECT p.id, p.name, p.unit, p.stock,
       round(GREATEST(p.stock, 0) * p.cost_price)::bigint AS stock_value,
       ls.last_sold_at
FROM products p
LEFT JOIN last_sales ls ON ls.product_id = p.id
WHERE p.is_active AND p.stock > 0
  AND p.created_at < sqlc.arg(since)::timestamptz
  AND (ls.last_sold_at IS NULL OR ls.last_sold_at < sqlc.arg(since)::timestamptz)
ORDER BY ls.last_sold_at ASC NULLS FIRST, stock_value DESC
LIMIT 30;

-- name: LowStockProducts :many
SELECT p.id, p.name, p.unit, p.stock, p.low_stock
FROM products p
WHERE p.is_active AND p.stock <= p.low_stock
ORDER BY (p.stock <= 0) DESC, p.stock - p.low_stock, lower(p.name)
LIMIT 100;

-- name: ExpiringProducts :many
SELECT p.id, p.name, p.unit, p.stock, p.expiry_date
FROM products p
WHERE p.is_active AND p.stock > 0 AND p.expiry_date IS NOT NULL AND p.expiry_date <= sqlc.arg(before)::date
ORDER BY p.expiry_date, lower(p.name)
LIMIT 100;

-- name: StockValue :one
SELECT COALESCE(SUM(round(stock * cost_price)) FILTER (WHERE stock > 0), 0)::bigint AS cost_value,
       COALESCE(SUM(round(stock * sell_price)) FILTER (WHERE stock > 0), 0)::bigint AS sell_value
FROM products
WHERE is_active;
