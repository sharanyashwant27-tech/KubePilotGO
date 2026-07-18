package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type ScalingHandler struct{ Service *services.ScalingService }

func writeScaling(c *gin.Context, value interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, value)
		return
	}
	if errors.Is(err, services.ErrKubernetesUnavailable) || errors.Is(err, services.ErrVPAUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
}
func scalingTarget(c *gin.Context) (string, string, bool) {
	ns, name := c.Query("namespace"), c.Query("name")
	if ns == "" {
		ns = c.Query("ns")
	}
	if ns == "" || name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return "", "", false
	}
	return ns, name, true
}
func (h *ScalingHandler) ListHPA(c *gin.Context) {
	result, err := h.Service.ListHPA(c.Request.Context(), c.Query("namespace"))
	writeScaling(c, gin.H{"items": result}, err)
}
func (h *ScalingHandler) GetHPA(c *gin.Context) {
	ns, name, ok := scalingTarget(c)
	if !ok {
		return
	}
	result, err := h.Service.GetHPA(c.Request.Context(), ns, name)
	writeScaling(c, result, err)
}
func (h *ScalingHandler) CreateHPA(c *gin.Context) {
	var in services.HPAInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid HPA payload"})
		return
	}
	result, err := h.Service.CreateHPA(c.Request.Context(), in)
	if err == nil {
		c.JSON(http.StatusCreated, result)
		return
	}
	writeScaling(c, nil, err)
}
func (h *ScalingHandler) UpdateHPA(c *gin.Context) {
	var in services.HPAInput
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return
	}
	result, err := h.Service.UpdateHPA(c.Request.Context(), in)
	writeScaling(c, result, err)
}
func (h *ScalingHandler) DeleteHPA(c *gin.Context) {
	ns, name, ok := scalingTarget(c)
	if !ok {
		return
	}
	err := h.Service.DeleteHPA(c.Request.Context(), ns, name)
	if err != nil {
		writeScaling(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}
func (h *ScalingHandler) ListVPA(c *gin.Context) {
	result, err := h.Service.ListVPA(c.Request.Context(), c.Query("namespace"))
	writeScaling(c, gin.H{"items": result}, err)
}
func (h *ScalingHandler) GetVPA(c *gin.Context) {
	ns, name, ok := scalingTarget(c)
	if !ok {
		return
	}
	result, err := h.Service.GetVPA(c.Request.Context(), ns, name)
	writeScaling(c, result, err)
}
func (h *ScalingHandler) ClusterAutoscaler(c *gin.Context) {
	result, err := h.Service.ClusterAutoscalerStatus(c.Request.Context())
	writeScaling(c, result, err)
}
