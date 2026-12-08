package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"dokon/backend/internal/db"
)

type Customer struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Phone         *string    `json:"phone"`
	Note          string     `json:"note"`
	IsActive      bool       `json:"is_active"`
	Balance       int64      `json:"balance"`
	DebtSince     *time.Time `json:"debt_since"`
	LastPaymentAt *time.Time `json:"last_payment_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type CustomerInput struct {
	Name  string  `json:"name"`
	Phone *string `json:"phone"`
	Note  string  `json:"note"`
}

func validateCustomer(in CustomerInput) (CustomerInput, error) {
	in.Name = clean(in.Name)
	in.Note = clean(in.Note)
	if !lengthBetween(in.Name, 1, 120) {
		return in, Invalid("name", "required")
	}
	if !lengthBetween(in.Note, 0, 500) {
		return in, Invalid("note", "length")
	}
	phone, err := optionalPhone(in.Phone)
	if err != nil {
		return in, err
	}
	in.Phone = phone
	return in, nil
}

type CustomerFilter struct {
	Q           string
	DebtorsOnly bool
	Sort        string // amount | age | name
	Page, Limit int
}

func (s *Store) ListCustomers(ctx context.Context, f CustomerFilter) (Page[Customer], error) {
	page, limit := NormalizePage(f.Page, f.Limit, 100)
	sort := f.Sort
	if sort != "amount" && sort != "age" {
		sort = "name"
	}
	rows, err := s.q.ListCustomers(ctx, db.ListCustomersParams{
		DebtorsOnly: f.DebtorsOnly, Q: clean(f.Q), Sort: sort, Off: offset(page, limit), Lim: int32(limit),
	})
	if err != nil {
		return Page[Customer]{}, err
	}
	out := Page[Customer]{Items: make([]Customer, len(rows)), Page: page, Limit: limit}
	for i, r := range rows {
		out.Items[i] = Customer{
			ID: r.ID, Name: r.Name, Phone: r.Phone, Note: r.Note, IsActive: r.IsActive, Balance: r.Balance,
			DebtSince: r.DebtSince, LastPaymentAt: r.LastPaymentAt, CreatedAt: r.CreatedAt,
		}
		out.Total = int(r.TotalCount)
	}
	return out, nil
}

func (s *Store) GetCustomer(ctx context.Context, id int64) (Customer, error) {
	r, err := s.q.GetCustomer(ctx, id)
	if err != nil {
		return Customer{}, notFound(err)
	}
	return Customer{
		ID: r.ID, Name: r.Name, Phone: r.Phone, Note: r.Note, IsActive: r.IsActive, Balance: r.Balance,
		DebtSince: r.DebtSince, LastPaymentAt: r.LastPaymentAt, CreatedAt: r.CreatedAt,
	}, nil
}

func (s *Store) CreateCustomer(ctx context.Context, in CustomerInput) (Customer, error) {
	in, err := validateCustomer(in)
	if err != nil {
		return Customer{}, err
	}
	c, err := s.q.CreateCustomer(ctx, db.CreateCustomerParams{Name: in.Name, Phone: in.Phone, Note: in.Note})
	if err != nil {
		return Customer{}, err
	}
	return s.GetCustomer(ctx, c.ID)
}

func (s *Store) UpdateCustomer(ctx context.Context, id int64, in CustomerInput) (Customer, error) {
	in, err := validateCustomer(in)
	if err != nil {
		return Customer{}, err
	}
	if _, err := s.q.UpdateCustomer(ctx, db.UpdateCustomerParams{ID: id, Name: in.Name, Phone: in.Phone, Note: in.Note}); err != nil {
		return Customer{}, notFound(err)
	}
	return s.GetCustomer(ctx, id)
}

// ArchiveCustomer hides a customer; only possible once they owe nothing.
func (s *Store) ArchiveCustomer(ctx context.Context, id int64) error {
	c, err := s.GetCustomer(ctx, id)
	if err != nil {
		return err
	}
	if c.Balance != 0 {
		return Fail(CodeCustomerHasDebt)
	}
	return s.q.ArchiveCustomer(ctx, id)
}

func (s *Store) Ledger(ctx context.Context, customerID int64) ([]db.ListLedgerRow, error) {
	return s.q.ListLedger(ctx, customerID)
}

type PaymentInput struct {
	Amount int64  `json:"amount"`
	Method string `json:"method"` // cash | card
	Note   string `json:"note"`
}

// AcceptPayment records a full or partial debt payment. Cash goes into the open
// shift's drawer; without an open shift it is recorded but not in any drawer.
func (s *Store) AcceptPayment(ctx context.Context, userID, customerID int64, in PaymentInput) (Customer, error) {
	in.Note = clean(in.Note)
	if in.Method != "cash" && in.Method != "card" {
		return Customer{}, Invalid("method", "invalid")
	}
	if in.Amount <= 0 || !validMoney(in.Amount) {
		return Customer{}, Invalid("amount", "invalid")
	}
	if !lengthBetween(in.Note, 0, 300) {
		return Customer{}, Invalid("note", "length")
	}
	err := s.tx(ctx, func(q *db.Queries) error {
		bal, err := q.GetCustomerBalanceForUpdate(ctx, customerID)
		if err != nil {
			return notFound(err)
		}
		if in.Amount > bal.Balance {
			return FailWith(CodeAmountExceedsDebt, map[string]any{"balance": bal.Balance})
		}
		var shiftID *int64
		if shift, err := q.GetOpenShiftForShare(ctx); err == nil {
			shiftID = &shift.ID
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, err = q.InsertLedgerEntry(ctx, db.InsertLedgerEntryParams{
			CustomerID: customerID, Type: "payment", Amount: -in.Amount, Method: &in.Method,
			ShiftID: shiftID, UserID: userID, Note: in.Note,
		})
		return err
	})
	if err != nil {
		return Customer{}, err
	}
	return s.GetCustomer(ctx, customerID)
}

// WriteOff forgives (part of) a debt; the owner must give a reason.
func (s *Store) WriteOff(ctx context.Context, userID, customerID int64, amount int64, reason string) (Customer, error) {
	reason = clean(reason)
	if amount <= 0 || !validMoney(amount) {
		return Customer{}, Invalid("amount", "invalid")
	}
	if !lengthBetween(reason, 3, 300) {
		return Customer{}, Invalid("reason", "required")
	}
	err := s.tx(ctx, func(q *db.Queries) error {
		bal, err := q.GetCustomerBalanceForUpdate(ctx, customerID)
		if err != nil {
			return notFound(err)
		}
		if amount > bal.Balance {
			return FailWith(CodeAmountExceedsDebt, map[string]any{"balance": bal.Balance})
		}
		_, err = q.InsertLedgerEntry(ctx, db.InsertLedgerEntryParams{
			CustomerID: customerID, Type: "writeoff", Amount: -amount, UserID: userID, Note: reason,
		})
		return err
	})
	if err != nil {
		return Customer{}, err
	}
	return s.GetCustomer(ctx, customerID)
}

func (s *Store) DebtTotals(ctx context.Context) (db.DebtTotalsRow, error) {
	return s.q.DebtTotals(ctx)
}
