package api

import (
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"dokon/backend/internal/auth"
	"dokon/backend/internal/store"
)

type Handler struct {
	store *store.Store
	auth  *auth.Manager
}

type Options struct {
	Store     *store.Store
	Auth      *auth.Manager
	StaticDir string
	// StaticFS is the embedded frontend, used when StaticDir is empty.
	StaticFS    fs.FS
	CORSOrigins []string
}

func NewRouter(opts Options) *gin.Engine {
	h := &Handler{store: opts.Store, auth: opts.Auth}

	r := gin.New()
	// Handlers pass *gin.Context to the store; make it carry the request's cancellation.
	r.ContextWithFallback = true
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:  opts.CORSOrigins,
		AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Authorization", "Content-Type"},
		ExposeHeaders: []string{"Content-Disposition"},
		MaxAge:        5 * time.Minute,
	}))

	// Health check for the hosting platform (Laravel Cloud probes /up).
	r.GET("/up", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	loginLimiter := newRateLimiter(20, time.Minute)

	api := r.Group("/api", maxBody(1<<20))
	api.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	pub := api.Group("/auth")
	pub.POST("/login", loginLimiter.middleware, h.login)
	pub.GET("/pin-users", h.pinUsers)
	pub.POST("/pin", loginLimiter.middleware, h.loginPin)
	pub.POST("/refresh", h.refresh)
	pub.POST("/logout", h.logout)

	a := api.Group("", h.requireAuth)
	owner := a.Group("", ownerOnly)

	a.GET("/me", h.me)
	a.PATCH("/me/locale", h.setLocale)
	owner.POST("/me/password", h.changePassword)

	a.GET("/settings", h.getSettings)
	owner.PUT("/settings", h.saveSettings)

	owner.GET("/users", h.listUsers)
	owner.POST("/users", h.createSeller)
	owner.PUT("/users/:id", h.updateUser)
	owner.POST("/users/:id/pin", h.setPin)

	a.GET("/categories", h.listCategories)
	owner.POST("/categories", h.createCategory)
	owner.PUT("/categories/:id", h.renameCategory)
	owner.DELETE("/categories/:id", h.deleteCategory)

	a.GET("/products", h.listProducts)
	a.GET("/products/search", h.searchProducts)
	a.GET("/products/popular", h.popularProducts)
	a.GET("/products/barcode/:code", h.productByBarcode)
	a.GET("/products/:id", h.getProduct)
	owner.GET("/products/:id/movements", h.productMovements)
	owner.POST("/products", h.createProduct)
	owner.PUT("/products/:id", h.updateProduct)
	owner.POST("/products/:id/active", h.setProductActive)
	owner.POST("/products/:id/adjust", h.adjustStock)
	owner.POST("/products/bulk", maxBody(10<<20), h.bulkProducts)
	owner.GET("/products-export", h.exportProducts)
	owner.POST("/products-import", maxBody(6<<20), h.importProducts)

	a.GET("/shifts/current", h.currentShift)
	a.POST("/shifts/open", h.openShift)
	a.POST("/shifts/cash", h.cashMovement)
	a.POST("/shifts/close", h.closeShift)
	owner.GET("/shifts", h.listShifts)
	owner.GET("/shifts/:id", h.getShift)

	a.POST("/sales", h.checkout)
	a.GET("/sales", h.listSales)
	a.GET("/sales/:id", h.getSale)
	owner.POST("/sales/:id/cancel", h.cancelSale)

	a.GET("/customers", h.listCustomers)
	a.GET("/customers/summary", h.debtSummary)
	a.POST("/customers", h.createCustomer)
	a.GET("/customers/:id", h.getCustomer)
	a.PUT("/customers/:id", h.updateCustomer)
	owner.DELETE("/customers/:id", h.archiveCustomer)
	a.POST("/customers/:id/payments", h.acceptPayment)
	owner.POST("/customers/:id/writeoff", h.writeOff)

	a.GET("/receipts", h.listReceipts)
	a.GET("/receipts/suppliers", h.suppliers)
	a.GET("/receipts/:id", h.getReceipt)
	a.POST("/receipts", h.createReceipt)

	a.GET("/alerts", h.alerts)
	owner.GET("/reports/summary", h.report)
	owner.GET("/reports/stock", h.stockReport)

	r.NoRoute(func(c *gin.Context) {
		switch {
		case strings.HasPrefix(c.Request.URL.Path, "/api/"):
			failCode(c, store.CodeNotFound)
		case opts.StaticDir != "":
			serveSPA(c, opts.StaticDir)
		case opts.StaticFS != nil:
			serveSPAFS(c, opts.StaticFS)
		default:
			failCode(c, store.CodeNotFound)
		}
	})

	return r
}

// serveSPA serves built frontend files and falls back to index.html for
// client-side routes.
func serveSPA(c *gin.Context, dir string) {
	path := filepath.Join(dir, filepath.Clean("/"+c.Request.URL.Path))
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		if strings.Contains(path, string(filepath.Separator)+"assets"+string(filepath.Separator)) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		c.File(path)
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.File(filepath.Join(dir, "index.html"))
}

// serveSPAFS is serveSPA for the frontend embedded in the binary.
func serveSPAFS(c *gin.Context, fsys fs.FS) {
	name := strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+c.Request.URL.Path)), "/")
	if info, err := fs.Stat(fsys, name); err != nil || info.IsDir() {
		name = "index.html"
	}
	if strings.HasPrefix(name, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	// Not http.FileServer: it redirects /index.html to /, which loops here.
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		failCode(c, store.CodeNotFound)
		return
	}
	ctype := mime.TypeByExtension(path.Ext(name))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	c.Data(http.StatusOK, ctype, data)
}
