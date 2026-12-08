// Package store holds the business rules on top of the sqlc queries: every
// operation that touches several tables runs in one transaction here.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"dokon/backend/internal/db"
)

type Store struct {
	pool *pgxpool.Pool
	q    *db.Queries
	tz   *time.Location
}

func New(pool *pgxpool.Pool, tz *time.Location) *Store {
	return &Store{pool: pool, q: db.New(pool), tz: tz}
}

func (s *Store) Location() *time.Location { return s.tz }

func (s *Store) tx(ctx context.Context, fn func(q *db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(s.q.WithTx(tx))
	})
}

// Error is a business error the client can translate: Code is a stable
// identifier ("shift_not_open"), Fields maps input fields to reason codes and
// Params carries values for the message ("total": 12000).
type Error struct {
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
	Params map[string]any    `json:"params,omitempty"`
}

func (e *Error) Error() string { return e.Code }

func Fail(code string) *Error { return &Error{Code: code} }

func FailWith(code string, params map[string]any) *Error {
	return &Error{Code: code, Params: params}
}

// Invalid reports a validation error on one input field.
func Invalid(field, reason string) *Error {
	return &Error{Code: CodeValidation, Fields: map[string]string{field: reason}}
}

const (
	CodeNotFound          = "not_found"
	CodeValidation        = "validation"
	CodeInvalidLogin      = "invalid_credentials"
	CodeInvalidPin        = "invalid_pin"
	CodeAccountLocked     = "account_locked"
	CodeShiftNotOpen      = "shift_not_open"
	CodeShiftAlreadyOpen  = "shift_already_open"
	CodeTotalChanged      = "total_changed"
	CodePaymentMismatch   = "payment_mismatch"
	CodeCustomerRequired  = "customer_required"
	CodeProductUnavail    = "product_unavailable"
	CodeSaleCancelled     = "sale_already_cancelled"
	CodeAmountExceedsDebt = "amount_exceeds_debt"
	CodeBarcodeTaken      = "barcode_taken"
	CodeNameTaken         = "name_taken"
	CodeCustomerHasDebt   = "customer_has_debt"
	CodeCannotChangeSelf  = "cannot_change_self"
)

var ErrNotFound = Fail(CodeNotFound)

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && (constraint == "" || pgErr.ConstraintName == constraint)
}

type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

func NormalizePage(page, limit, maxLimit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit
}

func offset(page, limit int) int32 { return int32((page - 1) * limit) }

func ptr[T any](v T) *T { return &v }
