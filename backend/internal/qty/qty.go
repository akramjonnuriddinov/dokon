// Package qty implements an exact quantity with three decimal places (grams,
// millilitres), stored as NUMERIC(14,3) and never handled as a float.
package qty

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Qty is a quantity in thousandths: 1.5 kg == Qty(1500).
type Qty int64

const Scale = 1000

// Max keeps every price × quantity product far from int64 overflow.
const Max Qty = 1_000_000 * Scale

var ErrInvalid = errors.New("invalid quantity")

func FromInt(n int64) Qty { return Qty(n * Scale) }

// Parse accepts "2", "1.5", "0,250" and rejects more than three decimals.
func Parse(s string) (Qty, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, ErrInvalid
	}
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" {
		whole = "0"
	}
	if len(frac) > 3 || !digits(whole) || (frac != "" && !digits(frac)) {
		return 0, ErrInvalid
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w > int64(Max/Scale) {
		return 0, ErrInvalid
	}
	f := int64(0)
	if frac != "" {
		f, _ = strconv.ParseInt(frac+strings.Repeat("0", 3-len(frac)), 10, 64)
	}
	q := Qty(w*Scale + f)
	if neg {
		q = -q
	}
	return q, nil
}

func digits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// String renders without trailing zeros: 1500 → "1.5", 2000 → "2".
func (q Qty) String() string {
	sign := ""
	n := int64(q)
	if n < 0 {
		sign, n = "-", -n
	}
	s := fmt.Sprintf("%s%d", sign, n/Scale)
	if frac := n % Scale; frac != 0 {
		s += "." + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
	}
	return s
}

// Total returns price × quantity in so'm, rounded half up.
func (q Qty) Total(price int64) int64 {
	p := price * int64(q)
	if p >= 0 {
		return (p + Scale/2) / Scale
	}
	return -((-p + Scale/2) / Scale)
}

// IsWhole reports whether q has no fractional part (required for "dona").
func (q Qty) IsWhole() bool { return int64(q)%Scale == 0 }

func (q Qty) MarshalJSON() ([]byte, error) { return []byte(q.String()), nil }

func (q *Qty) UnmarshalJSON(b []byte) error {
	v, err := Parse(strings.Trim(string(b), `"`))
	if err != nil {
		return err
	}
	*q = v
	return nil
}

// ScanNumeric lets pgx scan NUMERIC columns directly into Qty.
func (q *Qty) ScanNumeric(v pgtype.Numeric) error {
	if !v.Valid {
		*q = 0
		return nil
	}
	if v.NaN || v.InfinityModifier != pgtype.Finite {
		return ErrInvalid
	}
	n := new(big.Int).Set(v.Int)
	exp := int(v.Exp) + 3
	ten := big.NewInt(10)
	if exp >= 0 {
		n.Mul(n, new(big.Int).Exp(ten, big.NewInt(int64(exp)), nil))
	} else {
		// More than three decimals (e.g. an aggregate): round half away from zero.
		div := new(big.Int).Exp(ten, big.NewInt(int64(-exp)), nil)
		quo, rem := new(big.Int).QuoRem(n, div, new(big.Int))
		if new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2)).Cmp(div) >= 0 {
			quo.Add(quo, big.NewInt(int64(n.Sign())))
		}
		n = quo
	}
	if !n.IsInt64() {
		return ErrInvalid
	}
	*q = Qty(n.Int64())
	return nil
}

func (q Qty) NumericValue() (pgtype.Numeric, error) {
	return pgtype.Numeric{Int: big.NewInt(int64(q)), Exp: -3, Valid: true}, nil
}
