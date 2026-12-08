package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/store"
)

// currentShift returns {"shift": null} when the drawer is closed.
func (h *Handler) currentShift(c *gin.Context) {
	shift, err := h.store.CurrentShift(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"shift": shift})
}

func (h *Handler) openShift(c *gin.Context) {
	var in struct {
		OpeningCash int64 `json:"opening_cash"`
	}
	if !bind(c, &in) {
		return
	}
	shift, err := h.store.OpenShift(c, claimsOf(c).UserID(), in.OpeningCash)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"shift": shift})
}

func (h *Handler) cashMovement(c *gin.Context) {
	var in store.CashMovementInput
	if !bind(c, &in) {
		return
	}
	shift, err := h.store.AddCashMovement(c, claimsOf(c).UserID(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"shift": shift})
}

func (h *Handler) closeShift(c *gin.Context) {
	var in struct {
		CountedCash int64  `json:"counted_cash"`
		Note        string `json:"note"`
	}
	if !bind(c, &in) {
		return
	}
	shift, err := h.store.CloseShift(c, claimsOf(c).UserID(), in.CountedCash, in.Note)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, shift)
}

func (h *Handler) listShifts(c *gin.Context) {
	page, err := h.store.ListShifts(c, queryInt(c, "page", 1), queryInt(c, "limit", 20))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getShift(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	shift, err := h.store.GetShift(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, shift)
}

func (h *Handler) listReceipts(c *gin.Context) {
	page, err := h.store.ListReceipts(c, queryInt(c, "page", 1), queryInt(c, "limit", 30))
	if err != nil {
		fail(c, err)
		return
	}
	if !claimsOf(c).IsOwner() {
		for i := range page.Items {
			page.Items[i].HideCost()
		}
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) getReceipt(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	receipt, err := h.store.GetReceipt(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	if !claimsOf(c).IsOwner() {
		receipt.HideCost()
	}
	c.JSON(http.StatusOK, receipt)
}

func (h *Handler) createReceipt(c *gin.Context) {
	var in store.ReceiptInput
	if !bind(c, &in) {
		return
	}
	claims := claimsOf(c)
	receipt, err := h.store.CreateReceipt(c, claims.UserID(), claims.IsOwner(), in)
	if err != nil {
		fail(c, err)
		return
	}
	if !claims.IsOwner() {
		receipt.HideCost()
	}
	c.JSON(http.StatusCreated, receipt)
}

func (h *Handler) suppliers(c *gin.Context) {
	list, err := h.store.Suppliers(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) report(c *gin.Context) {
	anchor, ok := h.store.ParseDay(c.Query("date"))
	if !ok {
		fail(c, store.Invalid("date", "invalid"))
		return
	}
	r, err := h.store.Report(c, c.Query("period"), anchor)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Handler) stockReport(c *gin.Context) {
	r, err := h.store.StockReport(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *Handler) alerts(c *gin.Context) {
	a, err := h.store.Alerts(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}
