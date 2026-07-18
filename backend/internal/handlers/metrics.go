package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/prometheus"
	"github.com/yashs/kubepilotgo/internal/utils"
)

type MetricsHandler struct {
	Prom  *prometheus.Client
	Cache *utils.Cache
}

type metricPreset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Query       string `json:"query"`
	Unit        string `json:"unit"`
}

// Presets exposes safe, curated PromQL queries used by the dashboard.
func (h *MetricsHandler) Presets(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []metricPreset{
		{ID: "cpu", Name: "CPU", Description: "Cluster CPU usage", Query: "sum(rate(container_cpu_usage_seconds_total{container!=\"\"}[5m]))", Unit: "cores"},
		{ID: "memory", Name: "Memory", Description: "Working set memory", Query: "sum(container_memory_working_set_bytes{container!=\"\"})", Unit: "bytes"},
		{ID: "disk", Name: "Disk", Description: "Filesystem usage", Query: "sum(node_filesystem_size_bytes{fstype!~\"tmpfs|overlay\"} - node_filesystem_avail_bytes{fstype!~\"tmpfs|overlay\"})", Unit: "bytes"},
		{ID: "network", Name: "Network", Description: "Network receive rate", Query: "sum(rate(container_network_receive_bytes_total[5m]))", Unit: "bytes/sec"},
		{ID: "pods", Name: "Pods", Description: "Running pods", Query: "sum(kube_pod_status_phase{phase=\"Running\"})", Unit: "pods"},
		{ID: "namespaces", Name: "Namespaces", Description: "Namespaces", Query: "count(kube_namespace_created)", Unit: "namespaces"},
		{ID: "nodes", Name: "Nodes", Description: "Ready nodes", Query: "sum(kube_node_status_condition{condition=\"Ready\",status=\"true\"})", Unit: "nodes"},
		{ID: "containers", Name: "Containers", Description: "Running containers", Query: "count(container_last_seen{container!=\"\"})", Unit: "containers"},
		{ID: "cluster", Name: "Cluster health", Description: "Healthy nodes", Query: "avg(kube_node_status_condition{condition=\"Ready\",status=\"true\"}) * 100", Unit: "percent"},
	}})
}

func (h *MetricsHandler) Query(c *gin.Context) {
	if h.Prom == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "prometheus unavailable"})
		return
	}
	q := c.Query("query")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query required"})
		return
	}
	ctx := c.Request.Context()
	cacheKey := "prom:q:" + q
	if h.Cache != nil {
		if raw, ok := h.Cache.Get(ctx, cacheKey); ok {
			var cached interface{}
			if json.Unmarshal([]byte(raw), &cached) == nil {
				c.JSON(http.StatusOK, gin.H{"result": cached, "cached": true})
				return
			}
		}
	}
	result, err := h.Prom.Query(ctx, q)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	if h.Cache != nil {
		if b, err := json.Marshal(result); err == nil {
			h.Cache.Set(ctx, cacheKey, string(b), 15*time.Second)
		}
	}
	c.JSON(http.StatusOK, gin.H{"result": result})
}

func (h *MetricsHandler) QueryRange(c *gin.Context) {
	if h.Prom == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "prometheus unavailable"})
		return
	}
	q := c.Query("query")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query required"})
		return
	}
	end := time.Now()
	start := end.Add(-1 * time.Hour)
	step := 30 * time.Second
	if s := c.Query("start"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			start = t
		}
	}
	if e := c.Query("end"); e != "" {
		if t, err := time.Parse(time.RFC3339, e); err == nil {
			end = t
		}
	}
	if st := c.Query("step"); st != "" {
		if d, err := time.ParseDuration(st); err == nil {
			step = d
		}
	}
	result, err := h.Prom.QueryRange(c.Request.Context(), q, start, end, step)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"result": result})
}
