package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type YAMLHandler struct {
	Service *services.YAMLService
}

type applyRequest struct {
	YAML   string `json:"yaml" binding:"required"`
	DryRun bool   `json:"dryRun"`
	Force  bool   `json:"force"`
}

func (h *YAMLHandler) unavailable(c *gin.Context) bool {
	if h.Service != nil && h.Service.K8s != nil {
		return false
	}
	c.JSON(http.StatusServiceUnavailable, gin.H{"error": "kubernetes client unavailable"})
	return true
}

func (h *YAMLHandler) Get(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	content, err := h.Service.Get(c.Request.Context(), c.Query("kind"), c.DefaultQuery("namespace", "default"), c.Query("name"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"yaml": content})
}

func (h *YAMLHandler) Validate(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	var req applyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "yaml required"})
		return
	}
	items, err := h.Service.Validate(c.Request.Context(), req.YAML, req.Force)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *YAMLHandler) Apply(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	var req applyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "yaml required"})
		return
	}
	items, err := h.Service.Apply(c.Request.Context(), req.YAML, req.DryRun, req.Force)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "dryRun": req.DryRun})
}

func (h *YAMLHandler) Diff(c *gin.Context) {
	if h.unavailable(c) {
		return
	}
	var req applyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "yaml required"})
		return
	}
	items, err := h.Service.Diff(c.Request.Context(), req.YAML)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
