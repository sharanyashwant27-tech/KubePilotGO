package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type MonitoringHandler struct {
	PrometheusURL   string
	AlertManagerURL string
	GrafanaURL      string
	Client          *http.Client
}

// Status checks the configured monitoring endpoints without exposing their internals.
func (h *MonitoringHandler) Status(c *gin.Context) {
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	c.JSON(http.StatusOK, gin.H{"components": []gin.H{
		h.check(c.Request.Context(), client, "prometheus", h.PrometheusURL, "/-/ready"),
		h.check(c.Request.Context(), client, "alertmanager", h.AlertManagerURL, "/-/ready"),
		h.check(c.Request.Context(), client, "grafana", h.GrafanaURL, "/api/health"),
	}})
}

func (h *MonitoringHandler) check(ctx context.Context, client *http.Client, name, baseURL, healthPath string) gin.H {
	url := strings.TrimRight(baseURL, "/") + healthPath
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return gin.H{"name": name, "url": baseURL, "status": "unavailable", "error": err.Error()}
	}
	response, err := client.Do(request)
	if err != nil {
		return gin.H{"name": name, "url": baseURL, "status": "unavailable", "error": err.Error()}
	}
	defer response.Body.Close()
	status := "healthy"
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		status = "unhealthy"
	}
	return gin.H{"name": name, "url": baseURL, "status": status, "statusCode": response.StatusCode}
}
