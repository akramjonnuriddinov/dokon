package store

import (
	"context"
	"time"

	"dokon/backend/internal/db"
	"dokon/backend/internal/qty"
)

type ReceiptItemInput struct {
	ProductID int64   `json:"product_id"`
	Quantity  qty.Qty `json:"quantity"`
	// Owner only: a new purchase price (becomes the product's cost price) and
	// optionally a new selling price.
	CostPrice  *int64  `json:"cost_price"`
	SellPrice  *int64  `json:"sell_price"`
	ExpiryDate *string `json:"expiry_date"`
}

type ReceiptInput struct {
	Supplier string             `json:"supplier"`
	Note     string             `json:"note"`
	Items    []ReceiptItemInput `json:"items"`
}

type ReceiptItem struct {
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	Unit        string  `json:"unit"`
	Quantity    qty.Qty `json:"quantity"`
	CostPrice   *int64  `json:"cost_price,omitempty"`
	Total       *int64  `json:"total,omitempty"`
}

type Receipt struct {
	ID         int64         `json:"id"`
	Supplier   string        `json:"supplier"`
	Note       string        `json:"note"`
	TotalCost  *int64        `json:"total_cost,omitempty"`
	UserName   string        `json:"user_name"`
	ItemsCount int64         `json:"items_count"`
	CreatedAt  time.Time     `json:"created_at"`
	Items      []ReceiptItem `json:"items,omitempty"`
}

func (r *Receipt) HideCost() {
	r.TotalCost = nil
	for i := range r.Items {
		r.Items[i].CostPrice = nil
		r.Items[i].Total = nil
	}
}

// CreateReceipt records incoming goods: stock goes up and, when the owner gives
// a purchase price, it becomes the product's cost price (latest price wins).
func (s *Store) CreateReceipt(ctx context.Context, userID int64, isOwner bool, in ReceiptInput) (Receipt, error) {
	in.Supplier = clean(in.Supplier)
	in.Note = clean(in.Note)
	if !lengthBetween(in.Supplier, 0, 120) {
		return Receipt{}, Invalid("supplier", "length")
	}
	if !lengthBetween(in.Note, 0, 500) {
		return Receipt{}, Invalid("note", "length")
	}
	if len(in.Items) == 0 || len(in.Items) > 500 {
		return Receipt{}, Invalid("items", "required")
	}

	var id int64
	err := s.tx(ctx, func(q *db.Queries) error {
		receipt, err := q.InsertReceipt(ctx, db.InsertReceiptParams{Supplier: in.Supplier, Note: in.Note, UserID: userID})
		if err != nil {
			return err
		}
		id = receipt.ID

		var total int64
		for i, it := range in.Items {
			p, err := q.GetProduct(ctx, it.ProductID)
			if err != nil || !p.Product.IsActive {
				return FailWith(CodeProductUnavail, map[string]any{"id": it.ProductID, "row": i})
			}
			product := p.Product
			if !validQuantity(it.Quantity, product.Unit) {
				return &Error{Code: CodeValidation, Fields: map[string]string{"quantity": "invalid"}, Params: map[string]any{"name": product.Name}}
			}

			cost := product.CostPrice
			if isOwner && it.CostPrice != nil {
				if !validMoney(*it.CostPrice) {
					return Invalid("cost_price", "invalid")
				}
				cost = *it.CostPrice
				if cost != product.CostPrice {
					if err := q.SetCostPrice(ctx, db.SetCostPriceParams{ID: product.ID, CostPrice: cost}); err != nil {
						return err
					}
				}
			}
			if isOwner && it.SellPrice != nil && *it.SellPrice != product.SellPrice {
				if !validMoney(*it.SellPrice) {
					return Invalid("sell_price", "invalid")
				}
				if err := q.SetSellPrice(ctx, db.SetSellPriceParams{ID: product.ID, SellPrice: *it.SellPrice}); err != nil {
					return err
				}
			}
			if it.ExpiryDate != nil && clean(*it.ExpiryDate) != "" {
				expiry, err := parseDate(it.ExpiryDate)
				if err != nil {
					return Invalid("expiry_date", "invalid")
				}
				if err := q.SetExpiryDate(ctx, db.SetExpiryDateParams{ID: product.ID, ExpiryDate: expiry}); err != nil {
					return err
				}
			}

			lineTotal := it.Quantity.Total(cost)
			total += lineTotal
			if err := q.InsertReceiptItem(ctx, db.InsertReceiptItemParams{
				ReceiptID: receipt.ID, ProductID: product.ID, Quantity: it.Quantity, CostPrice: cost, Total: lineTotal,
			}); err != nil {
				return err
			}
			if err := moveStock(ctx, q, stockMove{productID: product.ID, kind: "receipt", delta: it.Quantity, userID: userID, receiptID: &receipt.ID}); err != nil {
				return err
			}
		}
		return q.SetReceiptTotal(ctx, db.SetReceiptTotalParams{ID: receipt.ID, TotalCost: total})
	})
	if err != nil {
		return Receipt{}, err
	}
	return s.GetReceipt(ctx, id)
}

func (s *Store) GetReceipt(ctx context.Context, id int64) (Receipt, error) {
	r, err := s.q.GetReceipt(ctx, id)
	if err != nil {
		return Receipt{}, notFound(err)
	}
	items, err := s.q.ListReceiptItems(ctx, id)
	if err != nil {
		return Receipt{}, err
	}
	out := Receipt{
		ID: r.ID, Supplier: r.Supplier, Note: r.Note, TotalCost: ptr(r.TotalCost), UserName: r.UserName,
		ItemsCount: int64(len(items)), CreatedAt: r.CreatedAt, Items: make([]ReceiptItem, len(items)),
	}
	for i, it := range items {
		out.Items[i] = ReceiptItem{
			ProductID: it.ProductID, ProductName: it.ProductName, Unit: it.Unit, Quantity: it.Quantity,
			CostPrice: ptr(it.CostPrice), Total: ptr(it.Total),
		}
	}
	return out, nil
}

func (s *Store) ListReceipts(ctx context.Context, page, limit int) (Page[Receipt], error) {
	page, limit = NormalizePage(page, limit, 100)
	rows, err := s.q.ListReceipts(ctx, db.ListReceiptsParams{Off: offset(page, limit), Lim: int32(limit)})
	if err != nil {
		return Page[Receipt]{}, err
	}
	out := Page[Receipt]{Items: make([]Receipt, len(rows)), Page: page, Limit: limit}
	for i, r := range rows {
		out.Items[i] = Receipt{
			ID: r.ID, Supplier: r.Supplier, Note: r.Note, TotalCost: ptr(r.TotalCost), UserName: r.UserName,
			ItemsCount: r.ItemsCount, CreatedAt: r.CreatedAt,
		}
		out.Total = int(r.TotalCount)
	}
	return out, nil
}

func (s *Store) Suppliers(ctx context.Context) ([]string, error) {
	return s.q.ListSuppliers(ctx)
}
