package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
	"gorm.io/gorm"
)

type AuthHandler struct {
	Service *services.AuthService
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password required"})
		return
	}
	accessToken, refreshToken, user, err := h.Service.Login(req.Username, req.Password)
	if err == services.ErrInvalidCredentials {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh token required"})
		return
	}
	accessToken, refreshToken, user, err := h.Service.Refresh(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken, "refreshToken": refreshToken, "user": user})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh token required"})
		return
	}
	if err := h.Service.Logout(req.RefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke refresh token"})
		return
	}
	c.Status(http.StatusNoContent)
}

type apiKeyRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *AuthHandler) CreateAPIKey(c *gin.Context) {
	var req apiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "API key name required"})
		return
	}
	userID, _ := c.Get("userId")
	key, rawKey, err := h.Service.CreateAPIKey(userID.(uint), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create API key"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"apiKey": key, "key": rawKey})
}

func (h *AuthHandler) ListAPIKeys(c *gin.Context) {
	userID, _ := c.Get("userId")
	keys, err := h.Service.ListAPIKeys(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list API keys"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"apiKeys": keys})
}

func (h *AuthHandler) DeleteAPIKey(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid API key id"})
		return
	}
	userID, _ := c.Get("userId")
	if err := h.Service.DeleteAPIKey(userID.(uint), uint(id)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "API key not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete API key"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) OIDCStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"configured": h.Service.OIDCConfigured()})
}

func (h *AuthHandler) OIDCLogin(c *gin.Context) {
	if !h.Service.OIDCConfigured() {
		c.JSON(http.StatusNotImplemented, gin.H{"error": services.ErrOIDCNotConfigured.Error()})
		return
	}
	state := make([]byte, 32)
	if _, err := rand.Read(state); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start OIDC login"})
		return
	}
	value := base64.RawURLEncoding.EncodeToString(state)
	url, err := h.Service.OIDCLoginURL(c.Request.Context(), value)
	if err == services.ErrOIDCNotConfigured {
		c.JSON(http.StatusNotImplemented, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to initialize OIDC provider"})
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("oidc_state", value, 300, "/", "", c.Request.TLS != nil, true)
	c.Redirect(http.StatusFound, url)
}

func (h *AuthHandler) OIDCCallback(c *gin.Context) {
	if !h.Service.OIDCConfigured() {
		c.JSON(http.StatusNotImplemented, gin.H{"error": services.ErrOIDCNotConfigured.Error()})
		return
	}
	state, err := c.Cookie("oidc_state")
	if err != nil || state == "" || state != c.Query("state") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid OIDC state"})
		return
	}
	c.SetCookie("oidc_state", "", -1, "/", "", c.Request.TLS != nil, true)
	accessToken, refreshToken, _, err := h.Service.OIDCCallback(c.Request.Context(), c.Query("code"))
	if err == services.ErrOIDCNotConfigured {
		c.JSON(http.StatusNotImplemented, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.Redirect(http.StatusFound, "/login?oidc_error=1")
		return
	}
	// Hand tokens to the SPA via URL fragment so they are not sent to the server on next navigation.
	c.Redirect(http.StatusFound, "/login#accessToken="+accessToken+"&refreshToken="+refreshToken)
}

func (h *AuthHandler) Me(c *gin.Context) {
	username, _ := c.Get("username")
	role, _ := c.Get("role")
	userID, _ := c.Get("userId")
	c.JSON(http.StatusOK, gin.H{
		"id":       userID,
		"username": username,
		"role":     role,
	})
}
