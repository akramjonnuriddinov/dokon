package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"dokon/backend/internal/db"
	"dokon/backend/internal/qty"
)

type Product struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name"`
	CategoryID   *int64      `json:"category_id"`
	CategoryName *string     `json:"category_name"`
	Unit         string      `json:"unit"`
	Barcode      *string     `json:"barcode"`
	CostPrice    *int64      `json:"cost_price,omitempty"`
	SellPrice    int64       `json:"sell_price"`
	Stock        qty.Qty     `json:"stock"`
	LowStock     qty.Qty     `json:"low_stock"`
	ExpiryDate   pgtype.Date `json:"expiry_date"`
	IsActive     bool        `json:"is_active"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// HideCost removes the purchase price for sellers.
func (p *Product) HideCost() { p.CostPrice = nil }

func toProduct(p db.Product, categoryName *string) Product {
	return Product{
		ID: p.ID, Name: p.Name, CategoryID: p.CategoryID, CategoryName: categoryName, Unit: p.Unit,
		Barcode: p.Barcode, CostPrice: ptr(p.CostPrice), SellPrice: p.SellPrice, Stock: p.Stock,
		LowStock: p.LowStock, ExpiryDate: p.ExpiryDate, IsActive: p.IsActive,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

type ProductInput struct {
	Name         string  `json:"name"`
	CategoryID   *int64  `json:"category_id"`
	CategoryName *string `json:"category_name"` // creates the category when it does not exist
	Unit         string  `json:"unit"`
	Barcode      *string `json:"barcode"`
	CostPrice    int64   `json:"cost_price"`
	SellPrice    int64   `json:"sell_price"`
	LowStock     qty.Qty `json:"low_stock"`
	ExpiryDate   *string `json:"expiry_date"`
	// Stock is the starting quantity on create; on bulk update it is a recount.
	Stock    *qty.Qty `json:"stock"`
	IsActive *bool    `json:"is_active"`
}

type validProduct struct {
	name       string
	categoryID *int64
	unit       string
	barcode    *string
	cost, sell int64
	lowStock   qty.Qty
	expiry     pgtype.Date
	stock      *qty.Qty
}

func (s *Store) validateProduct(ctx context.Context, q *db.Queries, in ProductInput) (validProduct, error) {
	v := validProduct{name: clean(in.Name), unit: in.Unit, cost: in.CostPrice, sell: in.SellPrice, lowStock: in.LowStock, stock: in.Stock}
	if !lengthBetween(v.name, 1, 200) {
		return v, Invalid("name", "required")
	}
	if v.unit == "" {
		v.unit = "dona"
	}
	if !units[v.unit] {
		return v, Invalid("unit", "invalid")
	}
	if in.Barcode != nil && clean(*in.Barcode) != "" {
		code := clean(*in.Barcode)
		if !barcodeRe.MatchString(code) {
			return v, Invalid("barcode", "invalid")
		}
		v.barcode = &code
	}
	if !validMoney(v.cost) {
		return v, Invalid("cost_price", "invalid")
	}
	if !validMoney(v.sell) {
		return v, Invalid("sell_price", "invalid")
	}
	if v.lowStock < 0 || v.lowStock > qty.Max {
		return v, Invalid("low_stock", "invalid")
	}
	expiry, err := parseDate(in.ExpiryDate)
	if err != nil {
		return v, Invalid("expiry_date", "invalid")
	}
	v.expiry = expiry
	if v.stock != nil {
		if *v.stock < -qty.Max || *v.stock > qty.Max || (v.unit == "dona" && !v.stock.IsWhole()) {
			return v, Invalid("stock", "invalid")
		}
	}

	v.categoryID = in.CategoryID
	if v.categoryID == nil && in.CategoryName != nil && clean(*in.CategoryName) != "" {
		id, err := findOrCreateCategory(ctx, q, clean(*in.CategoryName))
		if err != nil {
			return v, err
		}
		v.categoryID = &id
	}
	return v, nil
}

func findOrCreateCategory(ctx context.Context, q *db.Queries, name string) (int64, error) {
	if !lengthBetween(name, 1, 80) {
		return 0, Invalid("category_name", "length")
	}
	c, err := q.GetCategoryByName(ctx, name)
	if err == nil {
		return c.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	c, err = q.CreateCategory(ctx, name)
	return c.ID, err
}

// barcodeTaken turns the unique-index violation into a readable error.
func (s *Store) barcodeTaken(ctx context.Context, err error, barcode *string) error {
	if !isUniqueViolation(err, "products_barcode_key") || barcode == nil {
		return err
	}
	other, getErr := s.q.GetActiveProductByBarcode(ctx, ptr(clean(*barcode)))
	if getErr != nil {
		return Fail(CodeBarcodeTaken)
	}
	return FailWith(CodeBarcodeTaken, map[string]any{"name": other.Name, "id": other.ID})
}

type ProductFilter struct {
	Q          string
	CategoryID *int64
	Status     string // "", "low", "expiring", "archived"
	Page       int
	Limit      int
}

// ExpiryWarningDays: products expiring within this many days are flagged.
const ExpiryWarningDays = 7

func (s *Store) today() time.Time {
	now := time.Now().In(s.tz)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Store) expiryLimit() pgtype.Date {
	return pgtype.Date{Time: s.today().AddDate(0, 0, ExpiryWarningDays), Valid: true}
}

func (s *Store) ListProducts(ctx context.Context, f ProductFilter) (Page[Product], error) {
	page, limit := NormalizePage(f.Page, f.Limit, 500)
	params := db.ListProductsParams{
		Active:     f.Status != "archived",
		CategoryID: f.CategoryID,
		Q:          clean(f.Q),
		LowOnly:    f.Status == "low",
		Off:        offset(page, limit),
		Lim:        int32(limit),
	}
	if f.Status == "expiring" {
		params.ExpiringBefore = s.expiryLimit()
	}
	rows, err := s.q.ListProducts(ctx, params)
	if err != nil {
		return Page[Product]{}, err
	}
	out := Page[Product]{Items: make([]Product, len(rows)), Page: page, Limit: limit}
	for i, r := range rows {
		out.Items[i] = toProduct(r.Product, r.CategoryName)
		out.Total = int(r.TotalCount)
	}
	return out, nil
}

func (s *Store) SearchProducts(ctx context.Context, q string) ([]Product, error) {
	q = clean(q)
	if q == "" {
		return []Product{}, nil
	}
	rows, err := s.q.SearchProducts(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]Product, len(rows))
	for i, r := range rows {
		out[i] = toProduct(r, nil)
	}
	return out, nil
}

// PopularProducts are the quick-tap tiles on the checkout screen.
func (s *Store) PopularProducts(ctx context.Context) ([]Product, error) {
	top, err := s.q.TopProducts(ctx, db.TopProductsParams{
		FromTime: time.Now().AddDate(0, 0, -30), ToTime: time.Now().Add(time.Hour), Lim: 24,
	})
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(top))
	for i, t := range top {
		ids[i] = t.ProductID
	}
	rows, err := s.q.GetProductsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]db.Product{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	out := []Product{}
	for _, id := range ids {
		if p, ok := byID[id]; ok && p.IsActive {
			out = append(out, toProduct(p, nil))
		}
	}
	return out, nil
}

func (s *Store) GetProduct(ctx context.Context, id int64) (Product, error) {
	r, err := s.q.GetProduct(ctx, id)
	if err != nil {
		return Product{}, notFound(err)
	}
	return toProduct(r.Product, r.CategoryName), nil
}

func (s *Store) ProductByBarcode(ctx context.Context, code string) (Product, error) {
	p, err := s.q.GetActiveProductByBarcode(ctx, &code)
	if err != nil {
		return Product{}, notFound(err)
	}
	return toProduct(p, nil), nil
}

func (s *Store) CreateProduct(ctx context.Context, userID int64, in ProductInput) (Product, error) {
	var id int64
	err := s.tx(ctx, func(q *db.Queries) error {
		var err error
		id, err = s.createProduct(ctx, q, userID, in)
		return err
	})
	if err != nil {
		return Product{}, s.barcodeTaken(ctx, err, in.Barcode)
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) createProduct(ctx context.Context, q *db.Queries, userID int64, in ProductInput) (int64, error) {
	v, err := s.validateProduct(ctx, q, in)
	if err != nil {
		return 0, err
	}
	p, err := q.CreateProduct(ctx, db.CreateProductParams{
		Name: v.name, CategoryID: v.categoryID, Unit: v.unit, Barcode: v.barcode,
		CostPrice: v.cost, SellPrice: v.sell, LowStock: v.lowStock, ExpiryDate: v.expiry,
	})
	if err != nil {
		return 0, err
	}
	if v.stock != nil && *v.stock != 0 {
		if err := moveStock(ctx, q, stockMove{productID: p.ID, kind: "initial", delta: *v.stock, userID: userID}); err != nil {
			return 0, err
		}
	}
	return p.ID, nil
}

func (s *Store) UpdateProduct(ctx context.Context, id int64, in ProductInput) (Product, error) {
	err := s.tx(ctx, func(q *db.Queries) error {
		return s.updateProduct(ctx, q, id, in)
	})
	if err != nil {
		return Product{}, s.barcodeTaken(ctx, err, in.Barcode)
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) updateProduct(ctx context.Context, q *db.Queries, id int64, in ProductInput) error {
	current, err := q.GetProduct(ctx, id)
	if err != nil {
		return notFound(err)
	}
	v, err := s.validateProduct(ctx, q, in)
	if err != nil {
		return err
	}
	if v.unit == "dona" && current.Product.Unit != "dona" && !current.Product.Stock.IsWhole() {
		return Invalid("unit", "fractional_stock")
	}
	active := current.Product.IsActive
	if in.IsActive != nil {
		active = *in.IsActive
	}
	_, err = q.UpdateProduct(ctx, db.UpdateProductParams{
		ID: id, Name: v.name, CategoryID: v.categoryID, Unit: v.unit, Barcode: v.barcode,
		CostPrice: v.cost, SellPrice: v.sell, LowStock: v.lowStock, ExpiryDate: v.expiry, IsActive: active,
	})
	return err
}

// SetProductActive archives or restores a product. Products are never deleted:
// sales and receipts keep pointing at them.
func (s *Store) SetProductActive(ctx context.Context, id int64, active bool) (Product, error) {
	p, err := s.GetProduct(ctx, id)
	if err != nil {
		return Product{}, err
	}
	in := ProductInput{
		Name: p.Name, CategoryID: p.CategoryID, Unit: p.Unit, Barcode: p.Barcode, CostPrice: *p.CostPrice,
		SellPrice: p.SellPrice, LowStock: p.LowStock, IsActive: &active,
	}
	if p.ExpiryDate.Valid {
		in.ExpiryDate = ptr(p.ExpiryDate.Time.Format("2006-01-02"))
	}
	return s.UpdateProduct(ctx, id, in)
}

// AdjustStock sets the counted quantity (stocktaking) and records the difference.
func (s *Store) AdjustStock(ctx context.Context, userID, id int64, counted qty.Qty, note string) (Product, error) {
	err := s.tx(ctx, func(q *db.Queries) error {
		return s.adjustTo(ctx, q, userID, id, counted, clean(note))
	})
	if err != nil {
		return Product{}, err
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) adjustTo(ctx context.Context, q *db.Queries, userID, id int64, counted qty.Qty, note string) error {
	current, err := q.GetProduct(ctx, id)
	if err != nil {
		return notFound(err)
	}
	if counted < -qty.Max || counted > qty.Max || (current.Product.Unit == "dona" && !counted.IsWhole()) {
		return Invalid("stock", "invalid")
	}
	if !lengthBetween(note, 0, 200) {
		return Invalid("note", "length")
	}
	delta := counted - current.Product.Stock
	if delta == 0 {
		return nil
	}
	return moveStock(ctx, q, stockMove{productID: id, kind: "adjustment", delta: delta, userID: userID, note: note})
}

type stockMove struct {
	productID int64
	kind      string
	delta     qty.Qty
	userID    int64
	saleID    *int64
	receiptID *int64
	note      string
}

// moveStock is the only way stock changes: the product total and the ledger row
// are written together.
func moveStock(ctx context.Context, q *db.Queries, m stockMove) error {
	after, err := q.ChangeStock(ctx, db.ChangeStockParams{ID: m.productID, Delta: m.delta})
	if err != nil {
		return notFound(err)
	}
	return q.InsertStockMovement(ctx, db.InsertStockMovementParams{
		ProductID: m.productID, Type: m.kind, Quantity: m.delta, StockAfter: after,
		SaleID: m.saleID, ReceiptID: m.receiptID, UserID: m.userID, Note: m.note,
	})
}

func (s *Store) StockMovements(ctx context.Context, productID int64) ([]db.ListStockMovementsRow, error) {
	return s.q.ListStockMovements(ctx, productID)
}

// BulkRow is one line of the quick-entry grid or a CSV import.
type BulkRow struct {
	ID *int64 `json:"id"`
	ProductInput
}

type BulkError struct {
	Row    int            `json:"row"`
	Code   string         `json:"code"`
	Field  string         `json:"field,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

type BulkResult struct {
	Created int         `json:"created"`
	Updated int         `json:"updated"`
	Errors  []BulkError `json:"errors"`
}

// BulkSave creates or updates many products. A row updates an existing product
// when it has an id or a barcode that already exists; otherwise it creates one.
// Each row is saved on its own so one bad line does not lose the rest.
func (s *Store) BulkSave(ctx context.Context, userID int64, rows []BulkRow) (BulkResult, error) {
	res := BulkResult{Errors: []BulkError{}}
	for i, row := range rows {
		created := false
		err := s.tx(ctx, func(q *db.Queries) error {
			id := row.ID
			if id == nil && row.Barcode != nil && clean(*row.Barcode) != "" {
				if p, err := q.GetActiveProductByBarcode(ctx, ptr(clean(*row.Barcode))); err == nil {
					id = &p.ID
				}
			}
			if id == nil {
				created = true
				_, err := s.createProduct(ctx, q, userID, row.ProductInput)
				return err
			}
			if err := s.updateProduct(ctx, q, *id, row.ProductInput); err != nil {
				return err
			}
			if row.Stock != nil {
				return s.adjustTo(ctx, q, userID, *id, *row.Stock, "")
			}
			return nil
		})
		if err != nil {
			err = s.barcodeTaken(ctx, err, row.Barcode)
			var appErr *Error
			if !errors.As(err, &appErr) {
				return res, err
			}
			be := BulkError{Row: i, Code: appErr.Code, Params: appErr.Params}
			for field := range appErr.Fields {
				be.Field = field
			}
			res.Errors = append(res.Errors, be)
			continue
		}
		if created {
			res.Created++
		} else {
			res.Updated++
		}
	}
	return res, nil
}

type Category struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	ProductsCount int64  `json:"products_count"`
}

func (s *Store) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.q.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Category, len(rows))
	for i, r := range rows {
		out[i] = Category{ID: r.ID, Name: r.Name, ProductsCount: r.ProductsCount}
	}
	return out, nil
}

func (s *Store) CreateCategory(ctx context.Context, name string) (Category, error) {
	name = clean(name)
	if !lengthBetween(name, 1, 80) {
		return Category{}, Invalid("name", "required")
	}
	c, err := s.q.CreateCategory(ctx, name)
	if isUniqueViolation(err, "categories_name_key") {
		return Category{}, Fail(CodeNameTaken)
	}
	if err != nil {
		return Category{}, err
	}
	return Category{ID: c.ID, Name: c.Name}, nil
}

func (s *Store) RenameCategory(ctx context.Context, id int64, name string) (Category, error) {
	name = clean(name)
	if !lengthBetween(name, 1, 80) {
		return Category{}, Invalid("name", "required")
	}
	c, err := s.q.RenameCategory(ctx, db.RenameCategoryParams{ID: id, Name: name})
	if isUniqueViolation(err, "categories_name_key") {
		return Category{}, Fail(CodeNameTaken)
	}
	if err != nil {
		return Category{}, notFound(err)
	}
	return Category{ID: c.ID, Name: c.Name}, nil
}

// DeleteCategory leaves its products without a category.
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	n, err := s.q.DeleteCategory(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
