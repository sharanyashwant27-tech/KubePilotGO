package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type ClusterHandler struct {
	Service *services.ClusterService
}

func writeClusterResult(c *gin.Context, result interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, result)
		return
	}
	if errors.Is(err, services.ErrKubernetesUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
}

func (h *ClusterHandler) Info(c *gin.Context) {
	result, err := h.Service.Info(c.Request.Context())
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) ListNamespaces(c *gin.Context) {
	result, err := h.Service.ListNamespaces(c.Request.Context())
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) ListPods(c *gin.Context) {
	result, err := h.Service.ListPods(c.Request.Context(), c.Param("ns"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) GetPod(c *gin.Context) {
	result, err := h.Service.GetPod(c.Request.Context(), c.Param("ns"), c.Param("name"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) ListDeployments(c *gin.Context) {
	result, err := h.Service.ListDeployments(c.Request.Context(), c.Param("ns"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) GetDeployment(c *gin.Context) {
	result, err := h.Service.GetDeployment(c.Request.Context(), c.Param("ns"), c.Param("name"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) ListServices(c *gin.Context) {
	result, err := h.Service.ListServices(c.Request.Context(), c.Param("ns"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) GetConfigMap(c *gin.Context) {
	result, err := h.Service.GetConfigMap(c.Request.Context(), c.Param("ns"), c.Param("name"))
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) ListNodes(c *gin.Context) {
	result, err := h.Service.ListNodes(c.Request.Context())
	writeClusterResult(c, result, err)
}

func (h *ClusterHandler) Dashboard(c *gin.Context) {
	result, err := h.Service.DashboardOverview(c.Request.Context())
	writeClusterResult(c, result, err)
}
