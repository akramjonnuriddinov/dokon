package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"dokon/backend/internal/db"
	"dokon/backend/internal/qty"
)

type CheckoutItem struct {
	ProductID int64   `json:"product_id"`
	Quantity  qty.Qty `json:"quantity"`
}

type CheckoutInput struct {
	// ClientUID makes the request idempotent: a retried checkout returns the
	// sale it already created instead of selling twice.
	ClientUID  string         `json:"client_uid"`
	Items      []CheckoutItem `json:"items"`
	CustomerID *int64         `json:"customer_id"`
	Cash       int64          `json:"cash"`
	Card       int64          `json:"card"`
	Debt       int64          `json:"debt"`
	// Total is what the seller saw; if prices changed meanwhile the sale is refused.
	Total int64 `json:"total"`
}

type SaleItem struct {
	ID        int64   `json:"id"`
	ProductID int64   `json:"product_id"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	Quantity  qty.Qty `json:"quantity"`
	Price     int64   `json:"price"`
	CostPrice *int64  `json:"cost_price,omitempty"`
	Total     int64   `json:"total"`
}

type Sale struct {
	ID              int64      `json:"id"`
	ShiftID         int64      `json:"shift_id"`
	UserID          int64      `json:"user_id"`
	UserName        string     `json:"user_name"`
	CustomerID      *int64     `json:"customer_id"`
	CustomerName    *string    `json:"customer_name"`
	Total           int64      `json:"total"`
	Cash            int64      `json:"cash"`
	Card            int64      `json:"card"`
	Debt            int64      `json:"debt"`
	Profit          *int64     `json:"profit,omitempty"`
	Status          string     `json:"status"`
	CancelReason    *string    `json:"cancel_reason"`
	CancelledByName *string    `json:"cancelled_by_name"`
	CancelledAt     *time.Time `json:"cancelled_at"`
	CreatedAt       time.Time  `json:"created_at"`
	Items           []SaleItem `json:"items"`
}

// HideCost strips purchase prices and profit for sellers.
func (s *Sale) HideCost() {
	s.Profit = nil
	for i := range s.Items {
		s.Items[i].CostPrice = nil
	}
}

func (s *Store) Checkout(ctx context.Context, userID int64, in CheckoutInput) (Sale, error) {
	in.ClientUID = clean(in.ClientUID)
	if !lengthBetween(in.ClientUID, 8, 64) {
		return Sale{}, Invalid("client_uid", "required")
	}
	if len(in.Items) == 0 || len(in.Items) > 300 {
		return Sale{}, Invalid("items", "required")
	}
	if !validMoney(in.Cash) || !validMoney(in.Card) || !validMoney(in.Debt) {
		return Sale{}, Fail(CodePaymentMismatch)
	}

	if id, err := s.q.GetSaleIDByClientUID(ctx, in.ClientUID); err == nil {
		return s.GetSale(ctx, id)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return Sale{}, err
	}

	// The same product scanned twice becomes one line.
	quantities := map[int64]qty.Qty{}
	var order []int64
	for _, it := range in.Items {
		if _, seen := quantities[it.ProductID]; !seen {
			order = append(order, it.ProductID)
		}
		quantities[it.ProductID] += it.Quantity
	}

	var saleID int64
	err := s.tx(ctx, func(q *db.Queries) error {
		shift, err := q.GetOpenShiftForShare(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return Fail(CodeShiftNotOpen)
		}
		if err != nil {
			return err
		}

		products, err := q.GetProductsByIDs(ctx, order)
		if err != nil {
			return err
		}
		byID := map[int64]db.Product{}
		for _, p := range products {
			byID[p.ID] = p
		}

		type line struct {
			p     db.Product
			q     qty.Qty
			total int64
		}
		lines := make([]line, 0, len(order))
		var total int64
		for _, id := range order {
			p, ok := byID[id]
			if !ok || !p.IsActive {
				name := ""
				if ok {
					name = p.Name
				}
				return FailWith(CodeProductUnavail, map[string]any{"id": id, "name": name})
			}
			quantity := quantities[id]
			if !validQuantity(quantity, p.Unit) {
				return &Error{Code: CodeValidation, Fields: map[string]string{"quantity": "invalid"}, Params: map[string]any{"name": p.Name}}
			}
			l := line{p: p, q: quantity, total: quantity.Total(p.SellPrice)}
			total += l.total
			lines = append(lines, l)
		}

		if total != in.Total {
			return FailWith(CodeTotalChanged, map[string]any{"total": total})
		}
		if in.Cash+in.Card+in.Debt != total {
			return FailWith(CodePaymentMismatch, map[string]any{"total": total})
		}
		if in.Debt > 0 {
			if in.CustomerID == nil {
				return Fail(CodeCustomerRequired)
			}
			c, err := q.GetCustomer(ctx, *in.CustomerID)
			if err != nil || !c.IsActive {
				return Fail(CodeCustomerRequired)
			}
		}

		sale, err := q.InsertSale(ctx, db.InsertSaleParams{
			ClientUid: in.ClientUID, ShiftID: shift.ID, UserID: userID, CustomerID: in.CustomerID,
			Total: total, CashAmount: in.Cash, CardAmount: in.Card, DebtAmount: in.Debt,
		})
		if err != nil {
			return err
		}
		saleID = sale.ID

		for _, l := range lines {
			if err := q.InsertSaleItem(ctx, db.InsertSaleItemParams{
				SaleID: sale.ID, ProductID: l.p.ID, Name: l.p.Name, Unit: l.p.Unit, Quantity: l.q,
				Price: l.p.SellPrice, CostPrice: l.p.CostPrice, Total: l.total,
			}); err != nil {
				return err
			}
			// Stock may go below zero: the counter must never be blocked by stale
			// stock numbers. Negative stock shows up in the low-stock report.
			if err := moveStock(ctx, q, stockMove{productID: l.p.ID, kind: "sale", delta: -l.q, userID: userID, saleID: &sale.ID}); err != nil {
				return err
			}
		}

		if in.Debt > 0 {
			if _, err := q.InsertLedgerEntry(ctx, db.InsertLedgerEntryParams{
				CustomerID: *in.CustomerID, Type: "sale", Amount: in.Debt, SaleID: &sale.ID, ShiftID: &shift.ID, UserID: userID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if isUniqueViolation(err, "sales_client_uid_key") {
		// A parallel retry won the race; return its sale.
		id, getErr := s.q.GetSaleIDByClientUID(ctx, in.ClientUID)
		if getErr != nil {
			return Sale{}, getErr
		}
		return s.GetSale(ctx, id)
	}
	if err != nil {
		return Sale{}, err
	}
	return s.GetSale(ctx, saleID)
}

func (s *Store) GetSale(ctx context.Context, id int64) (Sale, error) {
	r, err := s.q.GetSale(ctx, id)
	if err != nil {
		return Sale{}, notFound(err)
	}
	items, err := s.q.ListSaleItems(ctx, id)
	if err != nil {
		return Sale{}, err
	}
	sale := Sale{
		ID: r.ID, ShiftID: r.ShiftID, UserID: r.UserID, UserName: r.UserName, CustomerID: r.CustomerID,
		CustomerName: r.CustomerName, Total: r.Total, Cash: r.CashAmount, Card: r.CardAmount, Debt: r.DebtAmount,
		Status: r.Status, CancelReason: r.CancelReason, CancelledByName: r.CancelledByName, CancelledAt: r.CancelledAt,
		CreatedAt: r.CreatedAt, Items: make([]SaleItem, len(items)),
	}
	var profit int64
	for i, it := range items {
		sale.Items[i] = SaleItem{
			ID: it.ID, ProductID: it.ProductID, Name: it.Name, Unit: it.Unit, Quantity: it.Quantity,
			Price: it.Price, CostPrice: ptr(it.CostPrice), Total: it.Total,
		}
		profit += it.Total - it.Quantity.Total(it.CostPrice)
	}
	sale.Profit = &profit
	return sale, nil
}

type SaleFilter struct {
	From, To time.Time
	Status   string
	Payment  string
	ShiftID  *int64
	UserID   *int64
	Page     int
	Limit    int
}

func (s *Store) ListSales(ctx context.Context, f SaleFilter) (Page[db.ListSalesRow], error) {
	page, limit := NormalizePage(f.Page, f.Limit, 100)
	params := db.ListSalesParams{
		FromTime: f.From, ToTime: f.To, ShiftID: f.ShiftID, UserID: f.UserID,
		Off: offset(page, limit), Lim: int32(limit),
	}
	if f.Status == "completed" || f.Status == "cancelled" {
		params.Status = &f.Status
	}
	if f.Payment == "cash" || f.Payment == "card" || f.Payment == "debt" {
		params.Payment = &f.Payment
	}
	rows, err := s.q.ListSales(ctx, params)
	if err != nil {
		return Page[db.ListSalesRow]{}, err
	}
	out := Page[db.ListSalesRow]{Items: rows, Page: page, Limit: limit}
	if len(rows) > 0 {
		out.Total = int(rows[0].TotalCount)
	}
	return out, nil
}

// CancelSale never deletes: it marks the sale cancelled with a reason, returns
// the goods to stock and removes the debt it created.
func (s *Store) CancelSale(ctx context.Context, userID, id int64, reason string) (Sale, error) {
	reason = clean(reason)
	if !lengthBetween(reason, 3, 300) {
		return Sale{}, Invalid("reason", "required")
	}
	err := s.tx(ctx, func(q *db.Queries) error {
		sale, err := q.GetSaleForUpdate(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if sale.Status != "completed" {
			return Fail(CodeSaleCancelled)
		}
		if err := q.CancelSale(ctx, db.CancelSaleParams{ID: id, CancelReason: &reason, CancelledBy: &userID}); err != nil {
			return err
		}
		items, err := q.ListSaleItems(ctx, id)
		if err != nil {
			return err
		}
		for _, it := range items {
			if err := moveStock(ctx, q, stockMove{productID: it.ProductID, kind: "sale_cancel", delta: it.Quantity, userID: userID, saleID: &id, note: reason}); err != nil {
				return err
			}
		}
		if sale.DebtAmount > 0 && sale.CustomerID != nil {
			if _, err := q.InsertLedgerEntry(ctx, db.InsertLedgerEntryParams{
				CustomerID: *sale.CustomerID, Type: "sale_cancel", Amount: -sale.DebtAmount, SaleID: &id, UserID: userID, Note: reason,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Sale{}, err
	}
	return s.GetSale(ctx, id)
}
