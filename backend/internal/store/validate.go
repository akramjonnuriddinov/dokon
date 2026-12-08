package store

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"dokon/backend/internal/qty"
)

// MaxMoney caps any single amount (100 billion so'm) to keep sums far from overflow.
const MaxMoney int64 = 100_000_000_000

var (
	pinRe     = regexp.MustCompile(`^\d{4,6}$`)
	barcodeRe = regexp.MustCompile(`^[0-9A-Za-z\-.]{1,64}$`)
	phoneRe   = regexp.MustCompile(`^\+998\d{9}$`)
)

var units = map[string]bool{"dona": true, "kg": true, "litr": true}

func clean(s string) string { return strings.TrimSpace(s) }

func lengthBetween(s string, min, max int) bool {
	n := utf8.RuneCountInString(s)
	return n >= min && n <= max
}

func validMoney(v int64) bool { return v >= 0 && v <= MaxMoney }

// validQuantity checks q > 0 and, for "dona", that it is whole.
func validQuantity(q qty.Qty, unit string) bool {
	if q <= 0 || q > qty.Max {
		return false
	}
	return unit != "dona" || q.IsWhole()
}

// NormalizePhone turns "90 123 45 67", "+998 90 123-45-67", "998901234567" into "+998901234567".
func NormalizePhone(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if len(digits) == 9 {
		digits = "998" + digits
	}
	phone := "+" + digits
	return phone, phoneRe.MatchString(phone)
}

// optionalPhone returns nil for an empty phone.
func optionalPhone(raw *string) (*string, error) {
	if raw == nil || clean(*raw) == "" {
		return nil, nil
	}
	phone, ok := NormalizePhone(*raw)
	if !ok {
		return nil, Invalid("phone", "invalid")
	}
	return &phone, nil
}

func parseDate(raw *string) (pgtype.Date, error) {
	if raw == nil || clean(*raw) == "" {
		return pgtype.Date{}, nil
	}
	t, err := time.Parse("2006-01-02", clean(*raw))
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func ValidPin(pin string) bool { return pinRe.MatchString(pin) }
