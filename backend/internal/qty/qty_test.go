package qty

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestParse(t *testing.T) {
	cases := map[string]Qty{"2": 2000, "1.5": 1500, "0,250": 250, ".5": 500, "-3": -3000, "0.001": 1}
	for in, want := range cases {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "abc", "1.2345", "1e3", "1.2.3", "99999999"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) expected error", bad)
		}
	}
}

func TestStringAndTotal(t *testing.T) {
	if s := Qty(1500).String(); s != "1.5" {
		t.Errorf("String = %s", s)
	}
	if s := Qty(-250).String(); s != "-0.25" {
		t.Errorf("String = %s", s)
	}
	// 0.333 kg × 10 001 so'm = 3330.333 → 3330
	if got := Qty(333).Total(10001); got != 3330 {
		t.Errorf("Total = %d", got)
	}
	// 0.5 × 1 001 = 500.5 → 501 (half up)
	if got := Qty(500).Total(1001); got != 501 {
		t.Errorf("Total = %d", got)
	}
}

func TestJSON(t *testing.T) {
	var v struct{ Q Qty }
	if err := json.Unmarshal([]byte(`{"Q":1.25}`), &v); err != nil || v.Q != 1250 {
		t.Fatalf("unmarshal number: %v %v", v.Q, err)
	}
	if err := json.Unmarshal([]byte(`{"Q":"2"}`), &v); err != nil || v.Q != 2000 {
		t.Fatalf("unmarshal string: %v %v", v.Q, err)
	}
	b, _ := json.Marshal(v)
	if string(b) != `{"Q":2}` {
		t.Fatalf("marshal: %s", b)
	}
}

func TestScanNumeric(t *testing.T) {
	var q Qty
	// 12.5 as Int=125, Exp=-1
	if err := q.ScanNumeric(pgtype.Numeric{Int: big.NewInt(125), Exp: -1, Valid: true}); err != nil || q != 12500 {
		t.Fatalf("scan: %v %v", q, err)
	}
	// 1.23456 rounds to 1.235
	if err := q.ScanNumeric(pgtype.Numeric{Int: big.NewInt(123456), Exp: -5, Valid: true}); err != nil || q != 1235 {
		t.Fatalf("scan round: %v %v", q, err)
	}
	// 3 × 10^2
	if err := q.ScanNumeric(pgtype.Numeric{Int: big.NewInt(3), Exp: 2, Valid: true}); err != nil || q != 300000 {
		t.Fatalf("scan exp: %v %v", q, err)
	}
}
