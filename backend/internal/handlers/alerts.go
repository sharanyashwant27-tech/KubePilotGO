package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/alerts"
	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/services"
)

type AlertsHandler struct {
	AM     *alerts.Client
	Store  *services.AlertsStoreService
	Notify *services.NotificationDispatchService
}

func (h *AlertsHandler) List(c *gin.Context) {
	if h.AM == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alertmanager unavailable"})
		return
	}
	items, err := h.AM.ListAlerts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if h.Store != nil {
		_ = h.Store.SyncHistory(items)
	}
	acks := []models.AlertAcknowledgement{}
	if h.Store != nil {
		acks, _ = h.Store.ListAcks()
	}
	ackSet := map[string]bool{}
	for _, a := range acks {
		ackSet[a.Fingerprint] = true
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "acknowledgements": acks, "ackedFingerprints": ackSet})
}

func (h *AlertsHandler) Silence(c *gin.Context) {
	if h.AM == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alertmanager unavailable"})
		return
	}
	var req alerts.SilenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.CreatedBy == "" {
		req.CreatedBy = "kubepilotgo"
	}
	if req.StartsAt.IsZero() {
		req.StartsAt = time.Now()
	}
	if req.EndsAt.IsZero() {
		req.EndsAt = time.Now().Add(2 * time.Hour)
	}
	out, err := h.AM.CreateSilence(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (h *AlertsHandler) History(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	items, err := h.Store.ListHistory(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AlertsHandler) Acknowledge(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	uid, ok := userIDFromCtx(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req struct {
		Fingerprint string `json:"fingerprint"`
		AlertName   string `json:"alertName"`
		Severity    string `json:"severity"`
		Note        string `json:"note"`
		Hours       int    `json:"hours"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Fingerprint == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fingerprint required"})
		return
	}
	ack, err := h.Store.Acknowledge(uid, req.Fingerprint, req.AlertName, req.Severity, req.Note, req.Hours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_ = h.Store.DB.Create(&models.AuditLog{
		UserID:   &uid,
		Action:   "alerts.acknowledge",
		Resource: req.Fingerprint,
		Details:  req.Note,
		IPAddress: c.ClientIP(),
	}).Error
	c.JSON(http.StatusOK, ack)
}

func (h *AlertsHandler) ListAcks(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	items, err := h.Store.ListAcks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AlertsHandler) ListChannels(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	items, err := h.Store.ListChannels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *AlertsHandler) UpsertChannel(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	var ch models.NotificationChannel
	if err := c.ShouldBindJSON(&ch); err != nil || ch.Name == "" || ch.Type == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and type required"})
		return
	}
	if ch.Config == "" {
		ch.Config = "{}"
	}
	if err := h.Store.UpsertChannel(&ch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ch)
}

func (h *AlertsHandler) DeleteChannel(c *gin.Context) {
	if h.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "alerts store unavailable"})
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Store.DeleteChannel(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *AlertsHandler) TestChannel(c *gin.Context) {
	if h.Notify == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "notification dispatch unavailable"})
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	out, err := h.Notify.TestChannel(uint(id))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}
