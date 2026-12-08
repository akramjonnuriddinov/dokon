package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/store"
)

// Error responses are {"error": {"code": "...", "fields": {...}, "params": {...}}};
// the frontend translates the code.
var codeStatus = map[string]int{
	store.CodeNotFound:          http.StatusNotFound,
	store.CodeValidation:        http.StatusUnprocessableEntity,
	store.CodeInvalidLogin:      http.StatusUnauthorized,
	store.CodeInvalidPin:        http.StatusUnauthorized,
	store.CodeAccountLocked:     http.StatusLocked,
	store.CodePaymentMismatch:   http.StatusUnprocessableEntity,
	store.CodeCustomerRequired:  http.StatusUnprocessableEntity,
	store.CodeAmountExceedsDebt: http.StatusUnprocessableEntity,
	codeUnauthorized:            http.StatusUnauthorized,
	codeForbidden:               http.StatusForbidden,
	codeBadRequest:              http.StatusBadRequest,
	codeRateLimited:             http.StatusTooManyRequests,
}

const (
	codeUnauthorized = "unauthorized"
	codeForbidden    = "forbidden"
	codeBadRequest   = "bad_request"
	codeRateLimited  = "rate_limited"
	codeInternal     = "internal"
)

func fail(c *gin.Context, err error) {
	var appErr *store.Error
	if errors.As(err, &appErr) {
		status, ok := codeStatus[appErr.Code]
		if !ok {
			status = http.StatusConflict
		}
		c.AbortWithStatusJSON(status, gin.H{"error": appErr})
		return
	}
	log.Printf("internal error: %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": store.Fail(codeInternal)})
}

func failCode(c *gin.Context, code string) {
	fail(c, store.Fail(code))
}

func bind(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		failCode(c, codeBadRequest)
		return false
	}
	return true
}

func idParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		failCode(c, store.CodeNotFound)
		return 0, false
	}
	return id, true
}

func queryInt(c *gin.Context, key string, fallback int) int {
	if v, err := strconv.Atoi(c.Query(key)); err == nil {
		return v
	}
	return fallback
}

func queryID(c *gin.Context, key string) *int64 {
	if v, err := strconv.ParseInt(c.Query(key), 10, 64); err == nil && v > 0 {
		return &v
	}
	return nil
}
