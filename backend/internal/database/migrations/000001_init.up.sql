-- Money is stored in so'm as BIGINT, quantities as NUMERIC(14,3) (kg/litr can be fractional).
-- Stock, debts and cash are append-only ledgers; the denormalised products.stock is
-- only ever changed together with a stock_movements row in the same transaction.

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    role          TEXT        NOT NULL CHECK (role IN ('owner', 'seller')),
    name          TEXT        NOT NULL,
    username      TEXT,
    password_hash TEXT,
    pin_hash      TEXT,
    locale        TEXT        NOT NULL DEFAULT 'uz' CHECK (locale IN ('uz', 'ru')),
    is_active     BOOLEAN     NOT NULL DEFAULT true,
    failed_logins INT         NOT NULL DEFAULT 0,
    locked_until  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (role <> 'owner' OR (username IS NOT NULL AND password_hash IS NOT NULL)),
    CHECK (role <> 'seller' OR pin_hash IS NOT NULL)
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username)) WHERE username IS NOT NULL;

CREATE TABLE refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX categories_name_key ON categories (lower(name));

CREATE TABLE products (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT          NOT NULL,
    category_id BIGINT        REFERENCES categories (id) ON DELETE SET NULL,
    unit        TEXT          NOT NULL DEFAULT 'dona' CHECK (unit IN ('dona', 'kg', 'litr')),
    barcode     TEXT,
    cost_price  BIGINT        NOT NULL DEFAULT 0 CHECK (cost_price >= 0),
    sell_price  BIGINT        NOT NULL CHECK (sell_price >= 0),
    stock       NUMERIC(14,3) NOT NULL DEFAULT 0,
    low_stock   NUMERIC(14,3) NOT NULL DEFAULT 0 CHECK (low_stock >= 0),
    expiry_date DATE,
    is_active   BOOLEAN       NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT now()
);
-- Archived products keep their barcode for history but free it for reuse.
CREATE UNIQUE INDEX products_barcode_key ON products (barcode) WHERE barcode IS NOT NULL AND is_active;
CREATE INDEX products_category_idx ON products (category_id);
CREATE INDEX products_name_idx ON products (lower(name));

CREATE TABLE customers (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    phone      TEXT,
    note       TEXT        NOT NULL DEFAULT '',
    is_active  BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX customers_name_idx ON customers (lower(name));

CREATE TABLE shifts (
    id            BIGSERIAL PRIMARY KEY,
    opened_by     BIGINT      NOT NULL REFERENCES users (id),
    opened_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    opening_cash  BIGINT      NOT NULL CHECK (opening_cash >= 0),
    closed_by     BIGINT      REFERENCES users (id),
    closed_at     TIMESTAMPTZ,
    expected_cash BIGINT,
    counted_cash  BIGINT CHECK (counted_cash >= 0),
    note          TEXT        NOT NULL DEFAULT ''
);
-- One cash drawer: at most one open shift at a time.
CREATE UNIQUE INDEX shifts_one_open ON shifts ((true)) WHERE closed_at IS NULL;

CREATE TABLE cash_movements (
    id         BIGSERIAL PRIMARY KEY,
    shift_id   BIGINT      NOT NULL REFERENCES shifts (id),
    user_id    BIGINT      NOT NULL REFERENCES users (id),
    type       TEXT        NOT NULL CHECK (type IN ('in', 'out')),
    amount     BIGINT      NOT NULL CHECK (amount > 0),
    note       TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX cash_movements_shift_idx ON cash_movements (shift_id);

CREATE TABLE sales (
    id            BIGSERIAL PRIMARY KEY,
    client_uid    TEXT        NOT NULL UNIQUE,
    shift_id      BIGINT      NOT NULL REFERENCES shifts (id),
    user_id       BIGINT      NOT NULL REFERENCES users (id),
    customer_id   BIGINT      REFERENCES customers (id),
    total         BIGINT      NOT NULL CHECK (total >= 0),
    cash_amount   BIGINT      NOT NULL DEFAULT 0 CHECK (cash_amount >= 0),
    card_amount   BIGINT      NOT NULL DEFAULT 0 CHECK (card_amount >= 0),
    debt_amount   BIGINT      NOT NULL DEFAULT 0 CHECK (debt_amount >= 0),
    status        TEXT        NOT NULL DEFAULT 'completed' CHECK (status IN ('completed', 'cancelled')),
    cancel_reason TEXT,
    cancelled_by  BIGINT      REFERENCES users (id),
    cancelled_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (cash_amount + card_amount + debt_amount = total),
    CHECK (debt_amount = 0 OR customer_id IS NOT NULL),
    CHECK (status <> 'cancelled' OR (cancel_reason IS NOT NULL AND cancelled_at IS NOT NULL))
);
CREATE INDEX sales_created_idx ON sales (created_at);
CREATE INDEX sales_shift_idx ON sales (shift_id);
CREATE INDEX sales_customer_idx ON sales (customer_id);

CREATE TABLE sale_items (
    id         BIGSERIAL PRIMARY KEY,
    sale_id    BIGINT        NOT NULL REFERENCES sales (id),
    product_id BIGINT        NOT NULL REFERENCES products (id),
    name       TEXT          NOT NULL,
    unit       TEXT          NOT NULL,
    quantity   NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    price      BIGINT        NOT NULL CHECK (price >= 0),
    cost_price BIGINT        NOT NULL CHECK (cost_price >= 0),
    total      BIGINT        NOT NULL CHECK (total >= 0)
);
CREATE INDEX sale_items_sale_idx ON sale_items (sale_id);
CREATE INDEX sale_items_product_idx ON sale_items (product_id);

-- amount > 0 increases the customer's debt, amount < 0 decreases it.
CREATE TABLE customer_ledger (
    id          BIGSERIAL PRIMARY KEY,
    customer_id BIGINT      NOT NULL REFERENCES customers (id),
    type        TEXT        NOT NULL CHECK (type IN ('sale', 'payment', 'writeoff', 'sale_cancel')),
    amount      BIGINT      NOT NULL CHECK (amount <> 0),
    method      TEXT CHECK (method IN ('cash', 'card')),
    sale_id     BIGINT      REFERENCES sales (id),
    shift_id    BIGINT      REFERENCES shifts (id),
    user_id     BIGINT      NOT NULL REFERENCES users (id),
    note        TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (type <> 'payment' OR (method IS NOT NULL AND amount < 0))
);
CREATE INDEX customer_ledger_customer_idx ON customer_ledger (customer_id, created_at);
CREATE INDEX customer_ledger_shift_idx ON customer_ledger (shift_id);

CREATE TABLE receipts (
    id         BIGSERIAL PRIMARY KEY,
    supplier   TEXT        NOT NULL DEFAULT '',
    note       TEXT        NOT NULL DEFAULT '',
    total_cost BIGINT      NOT NULL DEFAULT 0,
    user_id    BIGINT      NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX receipts_created_idx ON receipts (created_at);

CREATE TABLE receipt_items (
    id         BIGSERIAL PRIMARY KEY,
    receipt_id BIGINT        NOT NULL REFERENCES receipts (id),
    product_id BIGINT        NOT NULL REFERENCES products (id),
    quantity   NUMERIC(14,3) NOT NULL CHECK (quantity > 0),
    cost_price BIGINT        NOT NULL CHECK (cost_price >= 0),
    total      BIGINT        NOT NULL CHECK (total >= 0)
);
CREATE INDEX receipt_items_receipt_idx ON receipt_items (receipt_id);

CREATE TABLE stock_movements (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT        NOT NULL REFERENCES products (id),
    type        TEXT          NOT NULL CHECK (type IN ('initial', 'sale', 'sale_cancel', 'receipt', 'adjustment')),
    quantity    NUMERIC(14,3) NOT NULL,
    stock_after NUMERIC(14,3) NOT NULL,
    sale_id     BIGINT        REFERENCES sales (id),
    receipt_id  BIGINT        REFERENCES receipts (id),
    user_id     BIGINT        NOT NULL REFERENCES users (id),
    note        TEXT          NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX stock_movements_product_idx ON stock_movements (product_id, created_at);

-- Current debt per customer. debt_since is the date of the oldest debt that is still
-- unpaid when payments are applied to the oldest debts first (FIFO).
CREATE VIEW customer_balances AS
WITH debits AS (
    SELECT customer_id, created_at,
           SUM(amount) OVER (PARTITION BY customer_id ORDER BY created_at, id) AS running
    FROM customer_ledger
    WHERE amount > 0
),
credits AS (
    SELECT customer_id, -SUM(amount) AS paid
    FROM customer_ledger
    WHERE amount < 0
    GROUP BY customer_id
)
SELECT l.customer_id,
       SUM(l.amount)::bigint                                   AS balance,
       (MAX(l.created_at) FILTER (WHERE l.type = 'payment'))::timestamptz AS last_payment_at,
       (SELECT MIN(d.created_at)
          FROM debits d
          LEFT JOIN credits c ON c.customer_id = d.customer_id
         WHERE d.customer_id = l.customer_id
           AND d.running > COALESCE(c.paid, 0))::timestamptz   AS debt_since
FROM customer_ledger l
GROUP BY l.customer_id;
