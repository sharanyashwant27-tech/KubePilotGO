package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/helm"
	"github.com/yashs/kubepilotgo/internal/services"
)

type HelmHandler struct {
	Helm  *helm.Client
	Scope *services.ClusterScope
}

type helmReleaseRequest struct {
	Name    string `json:"name" binding:"required"`
	Chart   string `json:"chart" binding:"required"`
	Version string `json:"version"`
	Values  string `json:"values"`
}

func (h *HelmHandler) client(c *gin.Context) (*helm.Client, bool) {
	if h.Scope != nil {
		if id := services.ClusterIDFromContext(c.Request.Context()); id > 0 {
			clients, err := h.Scope.ResolveID(id)
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
				return nil, false
			}
			return helm.NewFromRest(clients.Rest), true
		}
	}
	if h.Helm == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "helm unavailable"})
		return nil, false
	}
	return h.Helm, true
}

func (h *HelmHandler) List(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	ns := c.Query("namespace")
	all := c.DefaultQuery("allNamespaces", "true") == "true"
	items, err := hc.List(ns, all)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *HelmHandler) Uninstall(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	if err := hc.Uninstall(c.Param("ns"), c.Param("name")); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "uninstalled"})
}

func (h *HelmHandler) Rollback(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	rev, _ := strconv.Atoi(c.DefaultQuery("revision", "0"))
	if err := hc.Rollback(c.Param("ns"), c.Param("name"), rev); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "rolled back"})
}

func (h *HelmHandler) Repos(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	items, err := hc.ListRepos()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *HelmHandler) AddRepo(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	var req helm.Repository
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and url are required"})
		return
	}
	if err := hc.AddRepo(req.Name, req.URL); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "added"})
}

func (h *HelmHandler) RemoveRepo(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	if err := hc.RemoveRepo(c.Param("name")); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "removed"})
}

func (h *HelmHandler) Search(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	items, err := hc.SearchCharts(c.Query("query"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *HelmHandler) Install(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	var req helmReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and chart are required"})
		return
	}
	item, err := hc.Install(c.Param("ns"), req.Name, req.Chart, req.Version, req.Values)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *HelmHandler) Upgrade(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	var req helmReleaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and chart are required"})
		return
	}
	item, err := hc.Upgrade(c.Param("ns"), c.Param("name"), req.Chart, req.Version, req.Values)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *HelmHandler) History(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	items, err := hc.History(c.Param("ns"), c.Param("name"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *HelmHandler) Values(c *gin.Context) {
	hc, ok := h.client(c)
	if !ok {
		return
	}
	values, err := hc.Values(c.Param("ns"), c.Param("name"), c.Query("all") == "true")
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"values": values})
}
