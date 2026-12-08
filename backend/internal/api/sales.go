package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/store"
)

func (h *Handler) checkout(c *gin.Context) {
	var in store.CheckoutInput
	if !bind(c, &in) {
		return
	}
	sale, err := h.store.Checkout(c, claimsOf(c).UserID(), in)
	if err != nil {
		fail(c, err)
		return
	}
	h.respondSale(c, http.StatusCreated, sale)
}

func (h *Handler) respondSale(c *gin.Context, status int, sale store.Sale) {
	if !claimsOf(c).IsOwner() {
		sale.HideCost()
	}
	c.JSON(status, sale)
}

func (h *Handler) getSale(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	sale, err := h.store.GetSale(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	h.respondSale(c, http.StatusOK, sale)
}

// listSales takes from/to as inclusive YYYY-MM-DD dates in the shop timezone.
func (h *Handler) listSales(c *gin.Context) {
	from, ok1 := h.store.ParseDay(c.Query("from"))
	to, ok2 := h.store.ParseDay(c.Query("to"))
	if !ok1 || !ok2 {
		fail(c, store.Invalid("from", "invalid"))
		return
	}
	fromStart, _ := h.store.PeriodRange("day", from)
	_, toEnd := h.store.PeriodRange("day", to)
	page, err := h.store.ListSales(c, store.SaleFilter{
		From: fromStart, To: toEnd,
		Status:  c.Query("status"),
		Payment: c.Query("payment"),
		ShiftID: queryID(c, "shift_id"),
		UserID:  queryID(c, "user_id"),
		Page:    queryInt(c, "page", 1),
		Limit:   queryInt(c, "limit", 30),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) cancelSale(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !bind(c, &in) {
		return
	}
	sale, err := h.store.CancelSale(c, claimsOf(c).UserID(), id, in.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	h.respondSale(c, http.StatusOK, sale)
}

func (h *Handler) listCustomers(c *gin.Context) {
	page, err := h.store.ListCustomers(c, store.CustomerFilter{
		Q:           c.Query("q"),
		DebtorsOnly: c.Query("debtors") == "1",
		Sort:        c.Query("sort"),
		Page:        queryInt(c, "page", 1),
		Limit:       queryInt(c, "limit", 30),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getCustomer(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	customer, err := h.store.GetCustomer(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	ledger, err := h.store.Ledger(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"customer": customer, "ledger": ledger})
}

func (h *Handler) createCustomer(c *gin.Context) {
	var in store.CustomerInput
	if !bind(c, &in) {
		return
	}
	customer, err := h.store.CreateCustomer(c, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, customer)
}

func (h *Handler) updateCustomer(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in store.CustomerInput
	if !bind(c, &in) {
		return
	}
	customer, err := h.store.UpdateCustomer(c, id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, customer)
}

func (h *Handler) archiveCustomer(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.store.ArchiveCustomer(c, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) acceptPayment(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in store.PaymentInput
	if !bind(c, &in) {
		return
	}
	customer, err := h.store.AcceptPayment(c, claimsOf(c).UserID(), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, customer)
}

func (h *Handler) writeOff(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Amount int64  `json:"amount"`
		Reason string `json:"reason"`
	}
	if !bind(c, &in) {
		return
	}
	customer, err := h.store.WriteOff(c, claimsOf(c).UserID(), id, in.Amount, in.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, customer)
}

func (h *Handler) debtSummary(c *gin.Context) {
	totals, err := h.store.DebtTotals(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"debt_total": totals.Total, "debtors": totals.Debtors})
}
