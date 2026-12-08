package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"dokon/backend/internal/db"
)

type Shift struct {
	ID           int64      `json:"id"`
	OpenedBy     int64      `json:"opened_by"`
	OpenedByName string     `json:"opened_by_name"`
	OpenedAt     time.Time  `json:"opened_at"`
	OpeningCash  int64      `json:"opening_cash"`
	ClosedByName *string    `json:"closed_by_name"`
	ClosedAt     *time.Time `json:"closed_at"`
	CountedCash  *int64     `json:"counted_cash"`
	// ExpectedCash is live for an open shift and frozen when it closes.
	ExpectedCash int64 `json:"expected_cash"`
	// Difference = counted − expected; negative means cash is missing.
	Difference *int64                    `json:"difference"`
	Note       string                    `json:"note"`
	Totals     db.ShiftTotalsRow         `json:"totals"`
	Movements  []db.ListCashMovementsRow `json:"movements"`
}

func expectedCash(opening int64, t db.ShiftTotalsRow) int64 {
	return opening + t.CashSales + t.CashDebtPayments + t.CashIn - t.CashOut
}

func (s *Store) fillShift(ctx context.Context, sh *Shift) error {
	totals, err := s.q.ShiftTotals(ctx, sh.ID)
	if err != nil {
		return err
	}
	sh.Totals = totals
	if sh.ClosedAt == nil {
		sh.ExpectedCash = expectedCash(sh.OpeningCash, totals)
	}
	if sh.CountedCash != nil {
		diff := *sh.CountedCash - sh.ExpectedCash
		sh.Difference = &diff
	}
	sh.Movements, err = s.q.ListCashMovements(ctx, sh.ID)
	return err
}

// CurrentShift returns the open shift, or nil when the drawer is closed.
func (s *Store) CurrentShift(ctx context.Context) (*Shift, error) {
	r, err := s.q.GetOpenShift(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sh := &Shift{
		ID: r.ID, OpenedBy: r.OpenedBy, OpenedByName: r.OpenedByName, OpenedAt: r.OpenedAt,
		OpeningCash: r.OpeningCash, Note: r.Note,
	}
	return sh, s.fillShift(ctx, sh)
}

func (s *Store) GetShift(ctx context.Context, id int64) (Shift, error) {
	r, err := s.q.GetShift(ctx, id)
	if err != nil {
		return Shift{}, notFound(err)
	}
	sh := Shift{
		ID: r.ID, OpenedBy: r.OpenedBy, OpenedByName: r.OpenedByName, OpenedAt: r.OpenedAt, OpeningCash: r.OpeningCash,
		ClosedByName: r.ClosedByName, ClosedAt: r.ClosedAt, CountedCash: r.CountedCash, Note: r.Note,
	}
	if r.ExpectedCash != nil {
		sh.ExpectedCash = *r.ExpectedCash
	}
	return sh, s.fillShift(ctx, &sh)
}

func (s *Store) OpenShift(ctx context.Context, userID, openingCash int64) (*Shift, error) {
	if !validMoney(openingCash) {
		return nil, Invalid("opening_cash", "invalid")
	}
	_, err := s.q.OpenShift(ctx, db.OpenShiftParams{OpenedBy: userID, OpeningCash: openingCash})
	if isUniqueViolation(err, "shifts_one_open") {
		return nil, Fail(CodeShiftAlreadyOpen)
	}
	if err != nil {
		return nil, err
	}
	return s.CurrentShift(ctx)
}

type CashMovementInput struct {
	Type   string `json:"type"` // in | out
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// AddCashMovement records money put into or taken out of the drawer
// (change brought from home, paying a supplier, the owner taking cash).
func (s *Store) AddCashMovement(ctx context.Context, userID int64, in CashMovementInput) (*Shift, error) {
	in.Note = clean(in.Note)
	if in.Type != "in" && in.Type != "out" {
		return nil, Invalid("type", "invalid")
	}
	if in.Amount <= 0 || !validMoney(in.Amount) {
		return nil, Invalid("amount", "invalid")
	}
	if !lengthBetween(in.Note, 1, 200) {
		return nil, Invalid("note", "required")
	}
	err := s.tx(ctx, func(q *db.Queries) error {
		shift, err := q.GetOpenShiftForShare(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return Fail(CodeShiftNotOpen)
		}
		if err != nil {
			return err
		}
		_, err = q.InsertCashMovement(ctx, db.InsertCashMovementParams{
			ShiftID: shift.ID, UserID: userID, Type: in.Type, Amount: in.Amount, Note: in.Note,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.CurrentShift(ctx)
}

// CloseShift freezes the expected cash and stores what the seller counted.
func (s *Store) CloseShift(ctx context.Context, userID, countedCash int64, note string) (Shift, error) {
	note = clean(note)
	if !validMoney(countedCash) {
		return Shift{}, Invalid("counted_cash", "invalid")
	}
	if !lengthBetween(note, 0, 300) {
		return Shift{}, Invalid("note", "length")
	}
	var id int64
	err := s.tx(ctx, func(q *db.Queries) error {
		shift, err := q.GetOpenShiftForUpdate(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return Fail(CodeShiftNotOpen)
		}
		if err != nil {
			return err
		}
		totals, err := q.ShiftTotals(ctx, shift.ID)
		if err != nil {
			return err
		}
		expected := expectedCash(shift.OpeningCash, totals)
		_, err = q.CloseShift(ctx, db.CloseShiftParams{
			ID: shift.ID, ClosedBy: &userID, ExpectedCash: &expected, CountedCash: &countedCash, Note: note,
		})
		id = shift.ID
		return err
	})
	if err != nil {
		return Shift{}, err
	}
	return s.GetShift(ctx, id)
}

func (s *Store) ListShifts(ctx context.Context, page, limit int) (Page[Shift], error) {
	page, limit = NormalizePage(page, limit, 100)
	rows, err := s.q.ListShifts(ctx, db.ListShiftsParams{Off: offset(page, limit), Lim: int32(limit)})
	if err != nil {
		return Page[Shift]{}, err
	}
	out := Page[Shift]{Items: make([]Shift, len(rows)), Page: page, Limit: limit}
	for i, r := range rows {
		sh := Shift{
			ID: r.ID, OpenedBy: r.OpenedBy, OpenedByName: r.OpenedByName, OpenedAt: r.OpenedAt, OpeningCash: r.OpeningCash,
			ClosedByName: r.ClosedByName, ClosedAt: r.ClosedAt, CountedCash: r.CountedCash, Note: r.Note,
		}
		if r.ExpectedCash != nil {
			sh.ExpectedCash = *r.ExpectedCash
		}
		if err := s.fillShift(ctx, &sh); err != nil {
			return out, err
		}
		sh.Movements = nil
		out.Items[i] = sh
		out.Total = int(r.TotalCount)
	}
	return out, nil
}
