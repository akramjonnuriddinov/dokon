package store

import (
	"context"
	"time"

	"dokon/backend/internal/db"
)

type Day struct {
	Date       string `json:"date"`
	SalesCount int64  `json:"sales_count"`
	Revenue    int64  `json:"revenue"`
	Profit     int64  `json:"profit"`
}

type Report struct {
	Period         string              `json:"period"`
	From           string              `json:"from"`
	To             string              `json:"to"` // inclusive
	SalesCount     int64               `json:"sales_count"`
	CancelledCount int64               `json:"cancelled_count"`
	Revenue        int64               `json:"revenue"`
	Cost           int64               `json:"cost"`
	Profit         int64               `json:"profit"`
	AverageCheck   int64               `json:"average_check"`
	Cash           int64               `json:"cash"`
	Card           int64               `json:"card"`
	Debt           int64               `json:"debt"`
	DebtPaidCash   int64               `json:"debt_paid_cash"`
	DebtPaidCard   int64               `json:"debt_paid_card"`
	DebtWrittenOff int64               `json:"debt_written_off"`
	DebtTotal      int64               `json:"debt_total"`
	Debtors        int64               `json:"debtors"`
	Days           []Day               `json:"days"`
	TopProducts    []db.TopProductsRow `json:"top_products"`
}

// PeriodRange returns [from, to) in the shop's timezone for a day, the Monday-based
// week or the month that contains anchor.
func (s *Store) PeriodRange(period string, anchor time.Time) (time.Time, time.Time) {
	a := anchor.In(s.tz)
	day := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, s.tz)
	switch period {
	case "week":
		offset := (int(day.Weekday()) + 6) % 7
		from := day.AddDate(0, 0, -offset)
		return from, from.AddDate(0, 0, 7)
	case "month":
		from := time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, s.tz)
		return from, from.AddDate(0, 1, 0)
	default:
		return day, day.AddDate(0, 0, 1)
	}
}

func (s *Store) Report(ctx context.Context, period string, anchor time.Time) (Report, error) {
	if period != "week" && period != "month" {
		period = "day"
	}
	from, to := s.PeriodRange(period, anchor)
	r := Report{Period: period, From: from.Format("2006-01-02"), To: to.AddDate(0, 0, -1).Format("2006-01-02")}

	sum, err := s.q.SalesSummary(ctx, db.SalesSummaryParams{FromTime: from, ToTime: to})
	if err != nil {
		return r, err
	}
	cost, err := s.q.SalesCost(ctx, db.SalesCostParams{FromTime: from, ToTime: to})
	if err != nil {
		return r, err
	}
	flow, err := s.q.DebtFlow(ctx, db.DebtFlowParams{FromTime: from, ToTime: to})
	if err != nil {
		return r, err
	}
	debts, err := s.q.DebtTotals(ctx)
	if err != nil {
		return r, err
	}
	r.SalesCount, r.CancelledCount = sum.SalesCount, sum.CancelledCount
	r.Revenue, r.Cash, r.Card, r.Debt = sum.Revenue, sum.Cash, sum.Card, sum.Debt
	r.Cost, r.Profit = cost, sum.Revenue-cost
	if sum.SalesCount > 0 {
		r.AverageCheck = sum.Revenue / sum.SalesCount
	}
	r.DebtPaidCash, r.DebtPaidCard, r.DebtWrittenOff = flow.PaidCash, flow.PaidCard, flow.WrittenOff
	r.DebtTotal, r.Debtors = debts.Total, debts.Debtors

	daily, err := s.q.DailySales(ctx, db.DailySalesParams{Tz: s.tz.String(), FromTime: from, ToTime: to})
	if err != nil {
		return r, err
	}
	byDate := map[string]db.DailySalesRow{}
	for _, d := range daily {
		byDate[d.Day.Time.Format("2006-01-02")] = d
	}
	r.Days = []Day{}
	if period != "day" {
		for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
			key := d.Format("2006-01-02")
			row := byDate[key]
			r.Days = append(r.Days, Day{Date: key, SalesCount: row.SalesCount, Revenue: row.Revenue, Profit: row.Profit})
		}
	}

	r.TopProducts, err = s.q.TopProducts(ctx, db.TopProductsParams{FromTime: from, ToTime: to, Lim: 10})
	return r, err
}

type StockReport struct {
	Low       []db.LowStockProductsRow `json:"low"`
	Expiring  []db.ExpiringProductsRow `json:"expiring"`
	Slow      []db.SlowProductsRow     `json:"slow"`
	SlowDays  int                      `json:"slow_days"`
	CostValue int64                    `json:"cost_value"`
	SellValue int64                    `json:"sell_value"`
}

// SlowDays: in stock but unsold for this long counts as slow-moving.
const SlowDays = 30

func (s *Store) StockReport(ctx context.Context) (StockReport, error) {
	var r StockReport
	var err error
	if r.Low, err = s.q.LowStockProducts(ctx); err != nil {
		return r, err
	}
	if r.Expiring, err = s.q.ExpiringProducts(ctx, s.expiryLimit()); err != nil {
		return r, err
	}
	if r.Slow, err = s.q.SlowProducts(ctx, time.Now().AddDate(0, 0, -SlowDays)); err != nil {
		return r, err
	}
	r.SlowDays = SlowDays
	value, err := s.q.StockValue(ctx)
	if err != nil {
		return r, err
	}
	r.CostValue, r.SellValue = value.CostValue, value.SellValue
	return r, nil
}

type Alerts struct {
	LowStock int64 `json:"low_stock"`
	Expiring int64 `json:"expiring"`
}

func (s *Store) Alerts(ctx context.Context) (Alerts, error) {
	c, err := s.q.ProductCounts(ctx, s.expiryLimit())
	if err != nil {
		return Alerts{}, err
	}
	return Alerts{LowStock: c.Low, Expiring: c.Expiring}, nil
}

// ParseDay parses YYYY-MM-DD in the shop timezone; empty means today.
func (s *Store) ParseDay(raw string) (time.Time, bool) {
	if raw == "" {
		return time.Now().In(s.tz), true
	}
	t, err := time.ParseInLocation("2006-01-02", raw, s.tz)
	return t, err == nil
}
