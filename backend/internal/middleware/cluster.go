package middleware

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

var clusterScopePath = regexp.MustCompile(`(?i)^/api(?:/v1)?/clusters/(\d+)(?:/|$)`)

// ResolveCluster reads the active managed-cluster ID from (in order):
// header X-Cluster-ID, query clusterId, or /clusters/:id/... path segments.
// It does not treat unrelated :id params (users, channels, etc.) as cluster IDs.
func ResolveCluster() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("X-Cluster-ID")
		if raw == "" {
			raw = c.Query("clusterId")
		}
		if raw == "" {
			if match := clusterScopePath.FindStringSubmatch(c.Request.URL.Path); len(match) == 2 {
				raw = match[1]
			}
		}
		id := services.ParseClusterID(raw)
		if id > 0 {
			c.Set("clusterId", id)
			c.Request = c.Request.WithContext(services.WithClusterID(c.Request.Context(), id))
		}
		c.Next()
	}
}

// RequireResolvedCluster ensures a managed cluster id is present when using nested routes.
func RequireResolvedCluster() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.Param("id")
		if raw == "" {
			raw = c.Param("clusterID")
		}
		id := services.ParseClusterID(raw)
		if id == 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "clusterID required"})
			return
		}
		c.Set("clusterId", id)
		c.Request = c.Request.WithContext(services.WithClusterID(c.Request.Context(), id))
		c.Next()
	}
}
