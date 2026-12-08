package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/qty"
	"dokon/backend/internal/store"
)

// forViewer hides purchase prices from sellers.
func forViewer(c *gin.Context, products []store.Product) []store.Product {
	if !claimsOf(c).IsOwner() {
		for i := range products {
			products[i].HideCost()
		}
	}
	return products
}

func (h *Handler) listProducts(c *gin.Context) {
	page, err := h.store.ListProducts(c, store.ProductFilter{
		Q:          c.Query("q"),
		CategoryID: queryID(c, "category_id"),
		Status:     c.Query("status"),
		Page:       queryInt(c, "page", 1),
		Limit:      queryInt(c, "limit", 50),
	})
	if err != nil {
		fail(c, err)
		return
	}
	page.Items = forViewer(c, page.Items)
	c.JSON(http.StatusOK, page)
}

func (h *Handler) searchProducts(c *gin.Context) {
	products, err := h.store.SearchProducts(c, c.Query("q"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, forViewer(c, products))
}

func (h *Handler) popularProducts(c *gin.Context) {
	products, err := h.store.PopularProducts(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, forViewer(c, products))
}

func (h *Handler) productByBarcode(c *gin.Context) {
	p, err := h.store.ProductByBarcode(c, c.Param("code"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, forViewer(c, []store.Product{p})[0])
}

func (h *Handler) getProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	p, err := h.store.GetProduct(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, forViewer(c, []store.Product{p})[0])
}

func (h *Handler) productMovements(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	rows, err := h.store.StockMovements(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rows)
}

func (h *Handler) createProduct(c *gin.Context) {
	var in store.ProductInput
	if !bind(c, &in) {
		return
	}
	p, err := h.store.CreateProduct(c, claimsOf(c).UserID(), in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) updateProduct(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in store.ProductInput
	if !bind(c, &in) {
		return
	}
	p, err := h.store.UpdateProduct(c, id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) setProductActive(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		IsActive bool `json:"is_active"`
	}
	if !bind(c, &in) {
		return
	}
	p, err := h.store.SetProductActive(c, id, in.IsActive)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) adjustStock(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Stock qty.Qty `json:"stock"`
		Note  string  `json:"note"`
	}
	if !bind(c, &in) {
		return
	}
	p, err := h.store.AdjustStock(c, claimsOf(c).UserID(), id, in.Stock, in.Note)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) bulkProducts(c *gin.Context) {
	var in struct {
		Rows []store.BulkRow `json:"rows"`
	}
	if !bind(c, &in) {
		return
	}
	if len(in.Rows) == 0 || len(in.Rows) > maxImportRows {
		fail(c, store.Invalid("rows", "count"))
		return
	}
	res, err := h.store.BulkSave(c, claimsOf(c).UserID(), in.Rows)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listCategories(c *gin.Context) {
	cats, err := h.store.ListCategories(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cats)
}

func (h *Handler) createCategory(c *gin.Context) {
	var in struct {
		Name string `json:"name"`
	}
	if !bind(c, &in) {
		return
	}
	cat, err := h.store.CreateCategory(c, in.Name)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, cat)
}

func (h *Handler) renameCategory(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !bind(c, &in) {
		return
	}
	cat, err := h.store.RenameCategory(c, id, in.Name)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cat)
}

func (h *Handler) deleteCategory(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.store.DeleteCategory(c, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
