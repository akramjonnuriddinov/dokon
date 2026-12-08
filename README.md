# Do‘kon — kassa, nasiya daftar va ombor

MVP for small neighbourhood shops: fast checkout, debt book (nasiya), stock receiving,
shift cash reconciliation and simple reports. UI in Uzbek (default) and Russian.

- **Frontend:** Vue 3 + TypeScript + Vite, Tailwind CSS, Element Plus, Pinia, Vue Router, vue-i18n
  (same design system as MedStore: `src/assets/css/main.css` tokens)
- **Backend:** Go, Gin, PostgreSQL, pgx + sqlc, golang-migrate, JWT (access + refresh)

## Run with Docker (everything)

```bash
docker compose up --build
```

- App: http://localhost:5174 · API: http://localhost:9098 · Postgres: localhost:5441 (dokon/dokon)
- Owner: `admin` / `secret`. Docker starts with demo data (sellers **Dilnoza / 1234**, **Jasur / 4321**);
  set `DEMO_DATA=false` for an empty shop.

## Run locally

```bash
docker compose up -d db                     # only Postgres
cd backend && DEMO_DATA=true go run .       # API on :9098, migrates on start
cd frontend && pnpm install && pnpm dev     # http://localhost:5174 (proxies /api)
```

Backend config: `backend/.env` (see `.env.example`). Demo data is only added to an empty database.

## Barcode scanning

- **USB/Bluetooth scanner** (keyboard mode): works everywhere a product is searched; at the checkout it is
  caught even when the search box is not focused.
- **Phone camera**: the "Kamera" button next to the search (checkout, receiving, products, product form).
  Continuous mode at the checkout — show items one after another; the same item in view is not added twice.
  Uses the browser's BarcodeDetector (Chrome on Android) or a WebAssembly reader (iPhone, others) served from
  our own server, so it works offline. EAN-13/8, UPC, Code 128/39, ITF, QR.
- **Camera needs https.** Phone browsers only allow the camera on `https://` (or `localhost`). Options:
  - Shop network: `cd backend && make cert IP=192.168.1.10`, set `TLS_CERT_FILE=certs/shop.crt`
    `TLS_KEY_FILE=certs/shop.key` and open `https://192.168.1.10:9098` (accept the warning once per phone).
  - Internet server with a domain: put it behind Caddy/nginx with a Let's Encrypt certificate.
  - Developing: `VITE_HTTPS=1 pnpm dev --host`, then open `https://<computer IP>:5174` on the phone.

## Roles

| | Owner (egasi) | Seller (sotuvchi) |
|---|---|---|
| Login | username + password | tap name, 4–6 digit PIN (shared device) |
| Checkout, debt payments, stock receiving, shift | ✓ | ✓ |
| Cost prices, profit, reports | ✓ | — (hidden by the API, not just the UI) |
| Prices, products, cancel sales, write off debts, users | ✓ | — |

5 wrong passwords/PINs lock the account for 5 minutes. Access tokens live 15 min; refresh tokens rotate
(30 days for the owner, 16 hours for sellers).

## Data rules

- Money: integer so‘m (`BIGINT`). Quantities: `NUMERIC(14,3)`, handled in Go as exact thousandths
  (`internal/qty`), never floats. Line total = price × quantity rounded half up — the same in Go and TS.
- Stock only changes through `stock_movements` (initial, sale, sale_cancel, receipt, adjustment), written
  in the same transaction as `products.stock`. Selling below zero is allowed (the counter is never blocked);
  it shows up as low stock.
- Debts are a ledger (`customer_ledger`): sale +, payment −, write-off −, sale cancel −. Balance and
  "unpaid since" (FIFO) come from the `customer_balances` view.
- Sales are never deleted. The owner cancels with a reason: goods return to stock, the debt part is reversed.
- Checkout is idempotent (`client_uid`), and refused with `total_changed` if prices changed meanwhile.
- One open shift (cash drawer) at a time. Expected cash = opening + cash sales + cash debt payments + cash
  in − cash out; cancelled sales don't count.
- Errors are `{"error": {"code", "fields", "params"}}`; the UI translates `errors.<code>`.

## Code map

```
backend/
  main.go
  internal/api/            Gin handlers, auth middleware, CSV import/export
  internal/store/          business rules and transactions (checkout, debts, shifts, receipts, reports, demo)
  internal/database/       connect + golang-migrate; migrations/ and sqlc queries/
  internal/db/             sqlc-generated code (make sqlc)
  internal/auth/ qty/ config/
frontend/src/
  pages/  layouts/  components/  features/{checkout,products,shift}/
  api/  stores/  i18n/locales/{uz,ru}.json  utils/
```

`make sqlc` regenerates queries (via Docker), `make migration name=...` adds a migration, `make test` runs Go tests.

## Not in this MVP (designed to be added later)

Payme/Click, online orders, Telegram bot, fiscal receipts, multi-store, AI features.

`test-barcodes/` has PNG barcodes of demo products (and one unknown code) — use "Rasmdan o‘qish" in the
camera window to test scanning on a computer without a camera.

## Presentation catalogue

`data/presentation-products.csv` has 175 products that local shops really stock (Coca-Cola, Hydrolife, Ahmad Tea,
Snickers, Ariel, …) with approximate 2026 so‘m prices and starting stock. Load it as the owner via
Mahsulotlar → Import (CSV), or `POST /api/products-import`. No barcodes: scan the real item in the product form to add one.
