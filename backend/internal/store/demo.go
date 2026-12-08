package store

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"dokon/backend/internal/qty"
)

type demoProduct struct {
	name, category, unit, barcode string
	cost, sell                    int64
	stock, low                    string
	expiryDays                    int // 0 = no expiry date
}

var demoProducts = []demoProduct{
	{"Kola 1,5 L", "Ichimliklar", "dona", "4780000000014", 11000, 13000, "48", "12", 0},
	{"Gazli suv 1 L", "Ichimliklar", "dona", "4780000000021", 6500, 8000, "36", "10", 0},
	{"Mineral suv 1,5 L", "Ichimliklar", "dona", "4780000000038", 3500, 5000, "60", "12", 0},
	{"Olma sharbati 1 L", "Ichimliklar", "dona", "4780000000045", 12000, 15000, "18", "6", 90},
	{"Qora choy 100 g", "Ichimliklar", "dona", "4780000000052", 9000, 12000, "25", "5", 0},
	{"Ko‘k choy 100 g", "Ichimliklar", "dona", "4780000000069", 8000, 11000, "30", "5", 0},
	{"Sut 1 L", "Sut mahsulotlari", "dona", "4780000000076", 9000, 11000, "40", "10", 2},
	{"Kefir 1 L", "Sut mahsulotlari", "dona", "4780000000083", 10000, 12500, "24", "6", 3},
	{"Qatiq 0,5 L", "Sut mahsulotlari", "dona", "4780000000090", 6000, 8000, "20", "5", 4},
	{"Smetana 400 g", "Sut mahsulotlari", "dona", "4780000000106", 14000, 17000, "15", "4", 6},
	{"Tvorog", "Sut mahsulotlari", "kg", "", 38000, 45000, "6", "2", 3},
	{"Sariyog‘ 200 g", "Sut mahsulotlari", "dona", "4780000000113", 19000, 23000, "16", "4", 25},
	{"Pishloq", "Sut mahsulotlari", "kg", "", 75000, 90000, "5", "1.5", 30},
	{"Non", "Non va shirinliklar", "dona", "", 3000, 4000, "80", "20", 1},
	{"Patir non", "Non va shirinliklar", "dona", "", 5000, 7000, "30", "8", 2},
	{"Pechenye", "Non va shirinliklar", "kg", "", 24000, 30000, "8", "2", 60},
	{"Shokolad 90 g", "Non va shirinliklar", "dona", "4780000000120", 11000, 14000, "40", "8", 180},
	{"Vafli 200 g", "Non va shirinliklar", "dona", "4780000000137", 7000, 9000, "35", "6", 120},
	{"Guruch (lazer)", "Bakaleya", "kg", "", 16000, 19000, "50", "10", 0},
	{"Un (1-nav)", "Bakaleya", "kg", "", 6000, 7500, "80", "20", 0},
	{"Shakar", "Bakaleya", "kg", "", 11000, 13000, "40", "10", 0},
	{"Paxta yog‘i 1 L", "Bakaleya", "dona", "4780000000144", 18000, 21000, "30", "6", 0},
	{"Makaron 400 g", "Bakaleya", "dona", "4780000000151", 6000, 7500, "45", "10", 0},
	{"Tuz 1 kg", "Bakaleya", "dona", "4780000000168", 2500, 3500, "25", "5", 0},
	{"Grechka 900 g", "Bakaleya", "dona", "4780000000175", 15000, 18000, "4", "5", 0},
	{"Tuxum", "Bakaleya", "dona", "", 1300, 1600, "300", "60", 14},
	{"Kolbasa (doktorskaya)", "Go‘sht mahsulotlari", "kg", "", 65000, 80000, "8", "2", 10},
	{"Sosiska", "Go‘sht mahsulotlari", "kg", "", 50000, 62000, "6", "2", 7},
	{"Kartoshka", "Meva va sabzavot", "kg", "", 4000, 5500, "100", "20", 0},
	{"Piyoz", "Meva va sabzavot", "kg", "", 3000, 4500, "60", "15", 0},
	{"Pomidor", "Meva va sabzavot", "kg", "", 9000, 12000, "25", "8", 0},
	{"Olma", "Meva va sabzavot", "kg", "", 10000, 14000, "30", "8", 0},
	{"Sovun", "Gigiyena", "dona", "4780000000182", 4000, 5500, "30", "6", 0},
	{"Tish pastasi", "Gigiyena", "dona", "4780000000199", 12000, 16000, "14", "4", 0},
	{"Shampun 400 ml", "Gigiyena", "dona", "4780000000205", 28000, 35000, "9", "3", 0},
	{"Kir yuvish kukuni 450 g", "Gigiyena", "dona", "4780000000212", 14000, 18000, "12", "4", 0},
	{"Gugurt", "Gigiyena", "dona", "4780000000229", 500, 1000, "50", "10", 0},
	{"Konserva (baliq)", "Bakaleya", "dona", "4780000000236", 16000, 20000, "20", "0", 400},
}

var demoCustomers = []CustomerInput{
	{Name: "Anvar aka (3-uy)", Phone: ptr("90 123 45 67"), Note: "Har oyning 10-sanasida to‘laydi"},
	{Name: "Dilfuza opa", Phone: ptr("93 555 12 34")},
	{Name: "Rustam (qo‘shni)", Phone: ptr("97 777 88 99")},
	{Name: "Mohira", Phone: ptr("99 444 22 11")},
	{Name: "Shavkat aka", Note: "Telefoni yo‘q, 5-uyda turadi"},
	{Name: "Zarina opa", Phone: ptr("91 333 66 77")},
}

// SeedDemo fills an empty shop with products, customers, two sellers and two
// weeks of sales history so the app can be tried right away.
func (s *Store) SeedDemo(ctx context.Context) error {
	var count int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&count); err != nil || count > 0 {
		return err
	}
	var ownerID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE role = 'owner' ORDER BY id LIMIT 1`).Scan(&ownerID); err != nil {
		return err
	}
	if _, err := s.SaveSettings(ctx, map[string]string{"shop_name": "Baraka do‘koni"}); err != nil {
		return err
	}
	seller1, err := s.CreateSeller(ctx, "Dilnoza", "1234")
	if err != nil {
		return err
	}
	seller2, err := s.CreateSeller(ctx, "Jasur", "4321")
	if err != nil {
		return err
	}
	sellers := []int64{seller1.ID, seller2.ID}

	now := time.Now().In(s.tz)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, s.tz)
	start := today.AddDate(0, 0, -45)

	var products []Product
	for _, d := range demoProducts {
		in := ProductInput{Name: d.name, CategoryName: ptr(d.category), Unit: d.unit, CostPrice: d.cost, SellPrice: d.sell}
		if d.barcode != "" {
			in.Barcode = ptr(d.barcode)
		}
		stock, _ := qty.Parse(d.stock)
		// Enough to last the simulated fortnight; topped up by receipts below.
		stock *= 3
		in.Stock = &stock
		in.LowStock, _ = qty.Parse(d.low)
		if d.expiryDays > 0 {
			in.ExpiryDate = ptr(today.AddDate(0, 0, d.expiryDays).Format("2006-01-02"))
		}
		p, err := s.CreateProduct(ctx, ownerID, in)
		if err != nil {
			return fmt.Errorf("demo product %s: %w", d.name, err)
		}
		products = append(products, p)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE products SET created_at = $1, updated_at = $1`, start); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `UPDATE stock_movements SET created_at = $1`, start); err != nil {
		return err
	}

	var customers []Customer
	for _, in := range demoCustomers {
		c, err := s.CreateCustomer(ctx, in)
		if err != nil {
			return err
		}
		customers = append(customers, c)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE customers SET created_at = $1, updated_at = $1`, start); err != nil {
		return err
	}

	rng := rand.New(rand.NewPCG(7, 42))
	// "Konserva" and "Shampun" never sell, so the slow-moving report has content.
	sellable := products[:len(products)-1]
	uid := 0

	for day := 13; day >= 1; day-- {
		date := today.AddDate(0, 0, -day)
		seller := sellers[day%2]
		shift, err := s.OpenShift(ctx, seller, 200_000)
		if err != nil {
			return err
		}
		at := func(minutes int) time.Time { return date.Add(8*time.Hour + time.Duration(minutes)*time.Minute) }

		if day == 10 || day == 4 {
			if err := s.demoReceipt(ctx, ownerID, products, rng, at(15)); err != nil {
				return err
			}
		}

		salesToday := 18 + rng.IntN(20)
		for i := 0; i < salesToday; i++ {
			uid++
			var items []CheckoutItem
			var total int64
			for n := 1 + rng.IntN(4); n > 0; n-- {
				p := sellable[rng.IntN(len(sellable))]
				if p.Name == "Shampun 400 ml" {
					continue
				}
				q := qty.FromInt(int64(1 + rng.IntN(3)))
				if p.Unit != "dona" {
					q = qty.Qty(250 * (1 + rng.IntN(8))) // 0.25 … 2 kg
				}
				items = append(items, CheckoutItem{ProductID: p.ID, Quantity: q})
				total += q.Total(p.SellPrice)
			}
			if len(items) == 0 {
				continue
			}
			in := CheckoutInput{ClientUID: fmt.Sprintf("demo-%06d", uid), Items: items, Total: total}
			switch r := rng.IntN(100); {
			case r < 66:
				in.Cash = total
			case r < 86:
				in.Card = total
			case r < 94:
				in.Debt = total
				in.CustomerID = &customers[rng.IntN(len(customers))].ID
			default:
				in.Cash = total / 2
				in.Debt = total - in.Cash
				in.CustomerID = &customers[rng.IntN(len(customers))].ID
			}
			sale, err := s.Checkout(ctx, seller, in)
			if err != nil {
				return fmt.Errorf("demo sale: %w", err)
			}
			if err := s.backdateSale(ctx, sale.ID, at(30+i*700/salesToday)); err != nil {
				return err
			}
		}

		// A couple of customers pay part of their debt.
		if day%3 == 0 {
			for _, c := range customers[:3] {
				cur, err := s.GetCustomer(ctx, c.ID)
				if err != nil || cur.Balance <= 0 {
					continue
				}
				amount := cur.Balance / 2 / 1000 * 1000
				if amount <= 0 {
					continue
				}
				if _, err := s.AcceptPayment(ctx, seller, c.ID, PaymentInput{Amount: amount, Method: "cash"}); err != nil {
					return err
				}
				if _, err := s.pool.Exec(ctx, `UPDATE customer_ledger SET created_at = $1 WHERE id = (SELECT max(id) FROM customer_ledger)`, at(600)); err != nil {
					return err
				}
			}
		}
		if day == 6 {
			if _, err := s.AddCashMovement(ctx, seller, CashMovementInput{Type: "out", Amount: 150_000, Note: "Non yetkazuvchiga to‘landi"}); err != nil {
				return err
			}
			if _, err := s.pool.Exec(ctx, `UPDATE cash_movements SET created_at = $1 WHERE id = (SELECT max(id) FROM cash_movements)`, at(240)); err != nil {
				return err
			}
		}

		cur, err := s.CurrentShift(ctx)
		if err != nil {
			return err
		}
		counted := cur.ExpectedCash
		switch day {
		case 9:
			counted -= 12_000
		case 5:
			counted += 3_000
		}
		if _, err := s.CloseShift(ctx, seller, counted, ""); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE shifts SET opened_at = $2, closed_at = $3 WHERE id = $1`, shift.ID, at(0), at(780)); err != nil {
			return err
		}
	}

	// A stocktake brings the simulated stock back to believable numbers, leaving
	// a few products genuinely low.
	lowOnPurpose := map[string]bool{"Grechka 900 g": true, "Smetana 400 g": true, "Pishloq": true, "Tish pastasi": true}
	for _, p := range products {
		cur, err := s.GetProduct(ctx, p.ID)
		if err != nil {
			return err
		}
		target := cur.Stock
		switch {
		case lowOnPurpose[p.Name]:
			target = cur.LowStock / 2
		case cur.Stock < cur.LowStock*2:
			target = cur.LowStock * 3
		default:
			continue
		}
		if cur.Unit == "dona" {
			target = target / qty.Scale * qty.Scale
		}
		if _, err := s.AdjustStock(ctx, ownerID, p.ID, target, "Inventarizatsiya"); err != nil {
			return err
		}
	}
	if _, err := s.pool.Exec(ctx, `UPDATE stock_movements SET created_at = $1 WHERE type = 'adjustment'`, today.Add(-3*time.Hour)); err != nil {
		return err
	}

	// One cancelled sale in the history, for the audit trail.
	var lastID int64
	if err := s.pool.QueryRow(ctx, `SELECT id FROM sales WHERE debt_amount = 0 ORDER BY id DESC LIMIT 1`).Scan(&lastID); err == nil {
		if _, err := s.CancelSale(ctx, ownerID, lastID, "Mijoz mahsulotni qaytardi"); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `UPDATE sales SET cancelled_at = created_at + interval '20 minutes' WHERE id = $1`, lastID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) backdateSale(ctx context.Context, saleID int64, at time.Time) error {
	_, err := s.pool.Exec(ctx, `
		WITH upd AS (UPDATE sales SET created_at = $2 WHERE id = $1)
		UPDATE customer_ledger SET created_at = $2 WHERE sale_id = $1`, saleID, at)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `UPDATE stock_movements SET created_at = $2 WHERE sale_id = $1`, saleID, at)
	return err
}

func (s *Store) demoReceipt(ctx context.Context, ownerID int64, products []Product, rng *rand.Rand, at time.Time) error {
	var items []ReceiptItemInput
	for _, p := range products[:len(products)-3] {
		if rng.IntN(3) != 0 {
			continue
		}
		q := qty.FromInt(int64(10 + rng.IntN(20)))
		items = append(items, ReceiptItemInput{ProductID: p.ID, Quantity: q, CostPrice: p.CostPrice})
	}
	if len(items) == 0 {
		return nil
	}
	r, err := s.CreateReceipt(ctx, ownerID, true, ReceiptInput{Supplier: "Ulgurji baza (Chorsu)", Items: items})
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		WITH upd AS (UPDATE receipts SET created_at = $2 WHERE id = $1)
		UPDATE stock_movements SET created_at = $2 WHERE receipt_id = $1`, r.ID, at)
	return err
}
