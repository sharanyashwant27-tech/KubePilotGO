package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/models"
	"gorm.io/gorm"
)

// AuditDB is set from main via SetAuditDB to avoid circular wiring in every handler.
var AuditDB *gorm.DB

func SetAuditDB(db *gorm.DB) {
	AuditDB = db
}

type auditBodyWriter struct {
	gin.ResponseWriter
	status int
}

func (w *auditBodyWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// AuditWrites records mutating API calls for the audit browser.
func AuditWrites() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		if strings.HasPrefix(path, "/api") && (strings.Contains(path, "/auth/login") || strings.Contains(path, "/auth/refresh") || strings.Contains(path, "/auth/logout")) {
			c.Next()
			return
		}
		var bodyPreview string
		if c.Request.Body != nil && c.Request.ContentLength > 0 && c.Request.ContentLength < 2048 {
			raw, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
			bodyPreview = string(raw)
			if len(bodyPreview) > 512 {
				bodyPreview = bodyPreview[:512]
			}
		}
		writer := &auditBodyWriter{ResponseWriter: c.Writer, status: 200}
		c.Writer = writer
		c.Next()
		if AuditDB == nil || writer.status >= 400 {
			return
		}
		var userID *uint
		if value, ok := c.Get("userId"); ok {
			if id, ok := value.(uint); ok {
				userID = &id
			}
		}
		_ = AuditDB.Create(&models.AuditLog{
			UserID:    userID,
			Action:    method + " " + path,
			Resource:  c.Request.URL.Path,
			Details:   bodyPreview,
			IPAddress: c.ClientIP(),
		}).Error
	}
}
