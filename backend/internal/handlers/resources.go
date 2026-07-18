package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type ResourceHandler struct {
	Service *services.ResourceService
}

func (h *ResourceHandler) ListKinds(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"kinds": []string{
			"pods", "deployments", "statefulsets", "daemonsets", "jobs", "cronjobs",
			"configmaps", "secrets", "services", "ingresses",
			"persistentvolumeclaims", "persistentvolumes", "storageclasses",
			"namespaces", "networkpolicies",
		},
	})
}

func (h *ResourceHandler) List(c *gin.Context) {
	if h.Service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "resources unavailable"})
		return
	}
	kind := c.Query("kind")
	if kind == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind is required"})
		return
	}
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "200"), 10, 64)
	out, err := h.Service.List(c.Request.Context(), kind, c.Query("namespace"), c.Query("labelSelector"), limit)
	if err != nil {
		writeResourceError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *ResourceHandler) Get(c *gin.Context) {
	if h.Service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "resources unavailable"})
		return
	}
	kind := c.Query("kind")
	name := c.Query("name")
	if kind == "" || name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind and name are required"})
		return
	}
	out, err := h.Service.Get(c.Request.Context(), kind, c.Query("namespace"), name)
	if err != nil {
		writeResourceError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *ResourceHandler) YAML(c *gin.Context) {
	if h.Service == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "resources unavailable"})
		return
	}
	kind := c.Query("kind")
	name := c.Query("name")
	if kind == "" || name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kind and name are required"})
		return
	}
	out, err := h.Service.YAML(c.Request.Context(), kind, c.Query("namespace"), name)
	if err != nil {
		writeResourceError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

func writeResourceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrKubernetesUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
}
