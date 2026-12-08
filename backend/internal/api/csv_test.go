package api

import "testing"

func TestParseProductsCSV(t *testing.T) {
	data := "\xEF\xBB\xBFNomi;Kategoriya;O‘lchov;Shtrix;Tan;Sotuv;Qoldiq;Min;Muddat\n" +
		"Non;Non;dona;;2 500;3 500;20;5;20.10.2026\n" +
		"Un;Bakaleya;кг;;6000;7500,00;10,5;;\n" +
		";;;;;;;;\n" +
		"Xato;;dona;;abc;100;;;\n"
	rows, errs, err := parseProductsCSV([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	non := rows[0].row
	if non.Name != "Non" || non.CostPrice != 2500 || non.SellPrice != 3500 || *non.ExpiryDate != "2026-10-20" || rows[0].line != 2 {
		t.Errorf("first row parsed wrong: %+v", non)
	}
	un := rows[1].row
	if un.Unit != "kg" || un.SellPrice != 7500 || un.Stock == nil || *un.Stock != 10500 {
		t.Errorf("second row parsed wrong: %+v", un)
	}
	if len(errs) != 1 || errs[0].Row != 5 || errs[0].Field != "cost_price" {
		t.Errorf("errors = %+v", errs)
	}
}

func TestParseMoney(t *testing.T) {
	cases := map[string]int64{"12 000": 12000, "": 0, "7500.00": 7500, "1 000 so‘m": 1000}
	for in, want := range cases {
		if got, ok := parseMoney(in); !ok || got != want {
			t.Errorf("parseMoney(%q) = %d, %v", in, got, ok)
		}
	}
	for _, bad := range []string{"12.5", "abc", "-5"} {
		if _, ok := parseMoney(bad); ok {
			t.Errorf("parseMoney(%q) should fail", bad)
		}
	}
}
