package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"dokon/backend/internal/auth"
	"dokon/backend/internal/store"
)

type session struct {
	AccessToken     string     `json:"access_token"`
	AccessExpiresAt time.Time  `json:"access_expires_at"`
	RefreshToken    string     `json:"refresh_token"`
	User            store.User `json:"user"`
}

func (h *Handler) issueSession(c *gin.Context, u store.User) {
	access, expires, err := h.auth.IssueAccess(u.ID, u.Role, u.Name)
	if err != nil {
		fail(c, err)
		return
	}
	refresh, hash, err := auth.NewRefreshToken()
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.store.SaveRefreshToken(c, u.ID, hash, time.Now().Add(auth.RefreshTTL(u.Role))); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, session{AccessToken: access, AccessExpiresAt: expires, RefreshToken: refresh, User: u})
}

func (h *Handler) login(c *gin.Context) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !bind(c, &in) {
		return
	}
	u, err := h.store.LoginOwner(c, in.Username, in.Password)
	if err != nil {
		fail(c, err)
		return
	}
	h.issueSession(c, u)
}

func (h *Handler) pinUsers(c *gin.Context) {
	users, err := h.store.PinUsers(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handler) loginPin(c *gin.Context) {
	var in struct {
		UserID int64  `json:"user_id"`
		Pin    string `json:"pin"`
	}
	if !bind(c, &in) {
		return
	}
	u, err := h.store.LoginPin(c, in.UserID, in.Pin)
	if err != nil {
		fail(c, err)
		return
	}
	h.issueSession(c, u)
}

func (h *Handler) refresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !bind(c, &in) || in.RefreshToken == "" {
		if !c.IsAborted() {
			failCode(c, codeUnauthorized)
		}
		return
	}
	u, err := h.store.UseRefreshToken(c, auth.HashToken(in.RefreshToken))
	if err != nil {
		failCode(c, codeUnauthorized)
		return
	}
	h.issueSession(c, u)
}

func (h *Handler) logout(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.ShouldBindJSON(&in)
	if in.RefreshToken != "" {
		if err := h.store.RevokeRefreshToken(c, auth.HashToken(in.RefreshToken)); err != nil {
			fail(c, err)
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	u, err := h.store.GetUser(c, claimsOf(c).UserID())
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *Handler) setLocale(c *gin.Context) {
	var in struct {
		Locale string `json:"locale"`
	}
	if !bind(c, &in) {
		return
	}
	if err := h.store.SetLocale(c, claimsOf(c).UserID(), in.Locale); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) changePassword(c *gin.Context) {
	var in struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if !bind(c, &in) {
		return
	}
	if err := h.store.ChangePassword(c, claimsOf(c).UserID(), in.Current, in.Next); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listUsers(c *gin.Context) {
	users, err := h.store.ListUsers(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handler) createSeller(c *gin.Context) {
	var in struct {
		Name string `json:"name"`
		Pin  string `json:"pin"`
	}
	if !bind(c, &in) {
		return
	}
	u, err := h.store.CreateSeller(c, in.Name, in.Pin)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, u)
}

func (h *Handler) updateUser(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Name     string `json:"name"`
		IsActive bool   `json:"is_active"`
	}
	if !bind(c, &in) {
		return
	}
	u, err := h.store.UpdateUser(c, claimsOf(c).UserID(), id, in.Name, in.IsActive)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *Handler) setPin(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var in struct {
		Pin string `json:"pin"`
	}
	if !bind(c, &in) {
		return
	}
	if err := h.store.SetPin(c, id, in.Pin); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getSettings(c *gin.Context) {
	settings, err := h.store.Settings(c)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (h *Handler) saveSettings(c *gin.Context) {
	var in map[string]string
	if !bind(c, &in) {
		return
	}
	settings, err := h.store.SaveSettings(c, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}
