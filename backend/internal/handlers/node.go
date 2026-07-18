package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

type NodeHandler struct {
	Service *services.NodeService
}

func writeNodeResult(c *gin.Context, status int, result interface{}, err error) {
	if err == nil {
		c.JSON(status, result)
		return
	}
	switch {
	case errors.Is(err, services.ErrKubernetesUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrNodeNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrRebootConfirm), errors.Is(err, services.ErrInvalidDrainOpts):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case apierrors.IsNotFound(err):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case apierrors.IsBadRequest(err), apierrors.IsInvalid(err):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case apierrors.IsConflict(err):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
}

func (h *NodeHandler) List(c *gin.Context) {
	result, err := h.Service.ListNodes(c.Request.Context())
	writeNodeResult(c, http.StatusOK, result, err)
}

func (h *NodeHandler) Get(c *gin.Context) {
	result, err := h.Service.GetNode(c.Request.Context(), c.Param("name"))
	writeNodeResult(c, http.StatusOK, result, err)
}

func (h *NodeHandler) Cordon(c *gin.Context) {
	result, err := h.Service.Cordon(c.Request.Context(), c.Param("name"))
	writeNodeResult(c, http.StatusOK, result, err)
}

func (h *NodeHandler) Uncordon(c *gin.Context) {
	result, err := h.Service.Uncordon(c.Request.Context(), c.Param("name"))
	writeNodeResult(c, http.StatusOK, result, err)
}

func (h *NodeHandler) Drain(c *gin.Context) {
	var opts services.DrainOptions
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&opts); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid drain body"})
			return
		}
	}
	result, err := h.Service.Drain(c.Request.Context(), c.Param("name"), opts)
	writeNodeResult(c, http.StatusOK, result, err)
}

func (h *NodeHandler) Reboot(c *gin.Context) {
	var opts services.RebootOptions
	if err := c.ShouldBindJSON(&opts); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body must include confirm:true"})
		return
	}
	result, err := h.Service.Reboot(c.Request.Context(), c.Param("name"), opts)
	writeNodeResult(c, http.StatusAccepted, result, err)
}
