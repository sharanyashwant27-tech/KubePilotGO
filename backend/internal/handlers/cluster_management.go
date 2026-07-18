package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type ClusterManagementHandler struct {
	Service *services.ClusterManagementService
}

func (h *ClusterManagementHandler) List(c *gin.Context) {
	items, err := h.Service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *ClusterManagementHandler) Add(c *gin.Context) {
	var input services.AddClusterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and kubeconfig required"})
		return
	}
	result, err := h.Service.Add(input)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *ClusterManagementHandler) Import(c *gin.Context) {
	var input services.ImportClusterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kubeconfig required"})
		return
	}
	result, err := h.Service.Import(input)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"items": result})
}

func (h *ClusterManagementHandler) Remove(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.Service.Remove(id); err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "removed"})
}

func (h *ClusterManagementHandler) Detail(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.Detail(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ClusterManagementHandler) Health(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.Health(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ClusterManagementHandler) Version(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.Version(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ClusterManagementHandler) APIServer(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.APIServer(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ClusterManagementHandler) Certificates(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.Certificates(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ClusterManagementHandler) Namespaces(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	result, err := h.Service.Namespaces(id)
	if err != nil {
		writeClusterMgmtError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func parseID(raw string) (uint, error) {
	n, err := strconv.ParseUint(raw, 10, 64)
	return uint(n), err
}

func writeClusterMgmtError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrClusterNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrClusterExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
