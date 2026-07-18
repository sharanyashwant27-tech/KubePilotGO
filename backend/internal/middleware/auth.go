package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/rbac"
	"github.com/yashs/kubepilotgo/internal/services"
	"github.com/yashs/kubepilotgo/internal/utils"
)

func JWTAuth(secret string, authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if strings.HasPrefix(header, "kpi_") {
			authenticateAPIKey(c, authService, header)
			return
		}
		if header == "" {
			for _, protocol := range strings.Split(c.GetHeader("Sec-WebSocket-Protocol"), ",") {
				protocol = strings.TrimSpace(protocol)
				if strings.HasPrefix(protocol, "bearer.") {
					header = "Bearer " + strings.TrimPrefix(protocol, "bearer.")
					break
				}
			}
		}
		if header == "" {
			// Also allow token via query for WebSocket clients
			header = c.Query("token")
			if header != "" && !strings.HasPrefix(strings.ToLower(header), "bearer ") {
				header = "Bearer " + header
			}
		}
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing authorization"})
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			return
		}
		claims, err := utils.ParseToken(secret, parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("userId", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Set("permissions", claims.Permissions)
		c.Next()
	}
}

func authenticateAPIKey(c *gin.Context, authService *services.AuthService, rawKey string) {
	if authService == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API key authentication unavailable"})
		return
	}
	user, err := authService.AuthenticateAPIKey(rawKey)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
		return
	}
	c.Set("userId", user.ID)
	c.Set("username", user.Username)
	c.Set("role", user.Role)
	c.Set("permissions", user.Permissions)
	c.Next()
}

func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		permissionsJSON, _ := c.Get("permissions")
		var permissions []string
		if raw, ok := permissionsJSON.(string); ok && raw != "" {
			_ = json.Unmarshal([]byte(raw), &permissions)
		}
		roleName, _ := role.(string)
		if !rbac.HasPermission(roleName, permissions, permission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		c.Next()
	}
}
