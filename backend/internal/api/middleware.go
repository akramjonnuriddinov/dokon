package api

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/auth"
)

const claimsKey = "claims"

// requireAuth accepts a valid Bearer access token.
func (h *Handler) requireAuth(c *gin.Context) {
	token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	if !ok || token == "" {
		failCode(c, codeUnauthorized)
		return
	}
	claims, err := h.auth.Parse(token)
	if err != nil {
		failCode(c, codeUnauthorized)
		return
	}
	c.Set(claimsKey, claims)
	c.Next()
}

// ownerOnly must run after requireAuth.
func ownerOnly(c *gin.Context) {
	if !claimsOf(c).IsOwner() {
		failCode(c, codeForbidden)
		return
	}
	c.Next()
}

func claimsOf(c *gin.Context) *auth.Claims {
	return c.MustGet(claimsKey).(*auth.Claims)
}

func maxBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}

// rateLimiter is a small fixed-window, per-IP limiter for the login endpoints.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*windowCount
}

type windowCount struct {
	start time.Time
	count int
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{limit: limit, window: window, hits: map[string]*windowCount{}}
	go func() {
		for range time.Tick(window) {
			rl.mu.Lock()
			for ip, wc := range rl.hits {
				if time.Since(wc.start) > rl.window {
					delete(rl.hits, ip)
				}
			}
			rl.mu.Unlock()
		}
	}()
	return rl
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	wc, ok := rl.hits[ip]
	if !ok || time.Since(wc.start) > rl.window {
		rl.hits[ip] = &windowCount{start: time.Now(), count: 1}
		return true
	}
	wc.count++
	return wc.count <= rl.limit
}

func (rl *rateLimiter) middleware(c *gin.Context) {
	if !rl.allow(c.ClientIP()) {
		failCode(c, codeRateLimited)
		return
	}
	c.Next()
}
