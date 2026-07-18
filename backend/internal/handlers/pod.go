package handlers

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type PodHandler struct {
	Service *services.PodService
}

type podTargetBody struct {
	Namespace          string `json:"namespace"`
	Name               string `json:"name"`
	GracePeriodSeconds *int64 `json:"gracePeriodSeconds"`
}

func writePodResult(c *gin.Context, result interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, result)
		return
	}
	writePodError(c, err)
}

func writePodError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrKubernetesUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrMetricsUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrNoControllerOwner):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrPodNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidLogFilter):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
}

func podTarget(c *gin.Context) (namespace, name string, ok bool) {
	namespace = c.Query("namespace")
	name = c.Query("name")
	if namespace == "" {
		namespace = c.Query("ns")
	}
	if name == "" {
		name = c.Query("pod")
	}
	if namespace == "" || name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return "", "", false
	}
	return namespace, name, true
}

// List handles GET /pods. With namespace+name query params, returns a single pod detail.
func (h *PodHandler) List(c *gin.Context) {
	namespace := c.Query("namespace")
	name := c.Query("name")
	if name == "" {
		name = c.Query("pod")
	}
	if namespace != "" && namespace != "all" && name != "" {
		result, err := h.Service.Get(c.Request.Context(), namespace, name)
		writePodResult(c, result, err)
		return
	}
	result, err := h.Service.List(c.Request.Context(), services.PodListOptions{
		Namespace: namespace,
		Search:    c.Query("search"),
		Phase:     c.Query("phase"),
		Node:      c.Query("node"),
	})
	writePodResult(c, result, err)
}

// Logs handles GET /pods/logs with Kubernetes log options and optional regex filtering.
func (h *PodHandler) Logs(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	options, ok := podLogOptions(c)
	if !ok {
		return
	}
	result, err := h.Service.Logs(c.Request.Context(), namespace, name, options)
	writePodResult(c, result, err)
}

// DownloadLogs returns the selected pod logs as a text attachment.
func (h *PodHandler) DownloadLogs(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	options, ok := podLogOptions(c)
	if !ok {
		return
	}
	result, err := h.Service.Logs(c.Request.Context(), namespace, name, options)
	if err != nil {
		writePodError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`.log"`)
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(result["raw"].(string)))
}

func podLogOptions(c *gin.Context) (services.PodLogOptions, bool) {
	options := services.PodLogOptions{
		Container:  c.Query("container"),
		TailLines:  200,
		Previous:   c.Query("previous") == "true",
		Timestamps: c.Query("timestamps") == "true",
		Filter:     c.Query("regex"),
	}
	if options.Filter != "" {
		if _, err := regexp.Compile(options.Filter); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid regex filter"})
			return options, false
		}
	}
	if raw := c.Query("tail"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tail must be a positive integer"})
			return options, false
		}
		options.TailLines = value
	}
	if raw := c.Query("sinceSeconds"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sinceSeconds must be a positive integer"})
			return options, false
		}
		options.SinceSeconds = &value
	}
	return options, true
}

// Events handles GET /pods/events?namespace=&name=
func (h *PodHandler) Events(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	result, err := h.Service.Events(c.Request.Context(), namespace, name)
	writePodResult(c, result, err)
}

// Restart handles POST /pods/restart with JSON {namespace,name}
func (h *PodHandler) Restart(c *gin.Context) {
	var body podTargetBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Namespace == "" || body.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return
	}
	err := h.Service.Restart(c.Request.Context(), body.Namespace, body.Name)
	if err != nil {
		writePodError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "restarted"})
}

// Delete handles DELETE /pods?namespace=&name= (optional gracePeriodSeconds)
func (h *PodHandler) Delete(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	var grace *int64
	if raw := c.Query("gracePeriodSeconds"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid gracePeriodSeconds"})
			return
		}
		grace = &v
	}
	err := h.Service.Delete(c.Request.Context(), namespace, name, grace)
	if err != nil {
		writePodError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// YAML handles GET /pods/yaml?namespace=&name=
func (h *PodHandler) YAML(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	yaml, err := h.Service.YAML(c.Request.Context(), namespace, name)
	if err != nil {
		writePodError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"yaml": yaml})
}

// Usage handles GET /pods/usage?namespace=&name=
func (h *PodHandler) Usage(c *gin.Context) {
	namespace, name, ok := podTarget(c)
	if !ok {
		return
	}
	result, err := h.Service.Usage(c.Request.Context(), namespace, name)
	writePodResult(c, result, err)
}
