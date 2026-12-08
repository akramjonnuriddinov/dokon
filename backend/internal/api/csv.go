package api

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/qty"
	"dokon/backend/internal/store"
)

const maxImportRows = 5000

// CSV column order for export and import. Excel opens and saves this format;
// the header row is always skipped on import.
var csvHeader = []string{
	"Nomi", "Kategoriya", "O‘lchov (dona/kg/litr)", "Shtrix-kod", "Tan narxi", "Sotuv narxi",
	"Qoldiq", "Minimal qoldiq", "Yaroqlilik muddati (YYYY-MM-DD)",
}

func (h *Handler) exportProducts(c *gin.Context) {
	page, err := h.store.ListProducts(c, store.ProductFilter{Limit: 500})
	if err != nil {
		fail(c, err)
		return
	}
	items := page.Items
	for p := 2; len(items) < page.Total; p++ {
		next, err := h.store.ListProducts(c, store.ProductFilter{Page: p, Limit: 500})
		if err != nil {
			fail(c, err)
			return
		}
		if len(next.Items) == 0 {
			break
		}
		items = append(items, next.Items...)
	}

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // BOM so Excel reads UTF-8
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write(csvHeader)
	for _, p := range items {
		expiry := ""
		if p.ExpiryDate.Valid {
			expiry = p.ExpiryDate.Time.Format("2006-01-02")
		}
		_ = w.Write([]string{
			p.Name, deref(p.CategoryName), p.Unit, deref(p.Barcode), fmt.Sprint(*p.CostPrice), fmt.Sprint(p.SellPrice),
			p.Stock.String(), p.LowStock.String(), expiry,
		})
	}
	w.Flush()

	name := fmt.Sprintf("mahsulotlar-%s.csv", time.Now().In(h.store.Location()).Format("2006-01-02"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (h *Handler) importProducts(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		failCode(c, codeBadRequest)
		return
	}
	f, err := file.Open()
	if err != nil {
		fail(c, err)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 5<<20))
	if err != nil {
		fail(c, err)
		return
	}

	rows, rowErrs, err := parseProductsCSV(data)
	if err != nil {
		fail(c, store.Invalid("file", "format"))
		return
	}
	res := store.BulkResult{Errors: rowErrs}
	if len(rows) > 0 {
		saved, err := h.store.BulkSave(c, claimsOf(c).UserID(), rowsOnly(rows))
		if err != nil {
			fail(c, err)
			return
		}
		res.Created, res.Updated = saved.Created, saved.Updated
		for _, e := range saved.Errors {
			e.Row = rows[e.Row].line
			res.Errors = append(res.Errors, e)
		}
	}
	c.JSON(http.StatusOK, res)
}

type csvRow struct {
	line int // 1-based line in the file, for error messages
	row  store.BulkRow
}

func rowsOnly(rows []csvRow) []store.BulkRow {
	out := make([]store.BulkRow, len(rows))
	for i, r := range rows {
		out[i] = r.row
	}
	return out
}

func parseProductsCSV(data []byte) ([]csvRow, []store.BulkError, error) {
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	firstLine, _, _ := bytes.Cut(data, []byte("\n"))
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.Comma = ';'
	if bytes.Count(firstLine, []byte(",")) > bytes.Count(firstLine, []byte(";")) {
		r.Comma = ','
	}
	records, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) > maxImportRows+1 {
		return nil, nil, fmt.Errorf("too many rows")
	}

	var rows []csvRow
	errs := []store.BulkError{}
	for i, rec := range records {
		if i == 0 {
			continue // header
		}
		line := i + 1
		get := func(n int) string {
			if n < len(rec) {
				return strings.TrimSpace(rec[n])
			}
			return ""
		}
		if strings.Join(rec, "") == "" {
			continue
		}
		in := store.ProductInput{Name: get(0), Unit: normalizeUnit(get(2))}
		if v := get(1); v != "" {
			in.CategoryName = &v
		}
		if v := get(3); v != "" {
			in.Barcode = &v
		}
		var ok bool
		if in.CostPrice, ok = parseMoney(get(4)); !ok {
			errs = append(errs, store.BulkError{Row: line, Code: store.CodeValidation, Field: "cost_price"})
			continue
		}
		if in.SellPrice, ok = parseMoney(get(5)); !ok {
			errs = append(errs, store.BulkError{Row: line, Code: store.CodeValidation, Field: "sell_price"})
			continue
		}
		if v := get(6); v != "" {
			q, err := qty.Parse(strings.ReplaceAll(v, " ", ""))
			if err != nil {
				errs = append(errs, store.BulkError{Row: line, Code: store.CodeValidation, Field: "stock"})
				continue
			}
			in.Stock = &q
		}
		if v := get(7); v != "" {
			q, err := qty.Parse(strings.ReplaceAll(v, " ", ""))
			if err != nil {
				errs = append(errs, store.BulkError{Row: line, Code: store.CodeValidation, Field: "low_stock"})
				continue
			}
			in.LowStock = q
		}
		if v := get(8); v != "" {
			d, ok := normalizeDate(v)
			if !ok {
				errs = append(errs, store.BulkError{Row: line, Code: store.CodeValidation, Field: "expiry_date"})
				continue
			}
			in.ExpiryDate = &d
		}
		rows = append(rows, csvRow{line: line, row: store.BulkRow{ProductInput: in}})
	}
	return rows, errs, nil
}

func normalizeUnit(s string) string {
	switch strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), ".")) {
	case "kg", "кг", "kilogramm", "килограмм":
		return "kg"
	case "litr", "l", "л", "литр":
		return "litr"
	default:
		return "dona"
	}
}

// parseMoney accepts "12 000", "12000", "12000.00"; empty means 0.
func parseMoney(s string) (int64, bool) {
	s = strings.NewReplacer(" ", "", " ", "", "so‘m", "", "сум", "").Replace(s)
	if whole, frac, found := strings.Cut(strings.ReplaceAll(s, ",", "."), "."); found {
		if strings.Trim(frac, "0") != "" {
			return 0, false
		}
		s = whole
	}
	if s == "" {
		return 0, true
	}
	var v int64
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		v = v*10 + int64(r-'0')
		if v > store.MaxMoney {
			return 0, false
		}
	}
	return v, true
}

func normalizeDate(s string) (string, bool) {
	for _, layout := range []string{"2006-01-02", "02.01.2006", "2.1.2006", "02/01/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}
