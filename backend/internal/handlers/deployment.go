package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yashs/kubepilotgo/internal/services"
)

type DeploymentHandler struct{ Service *services.DeploymentService }
type deploymentTarget struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}
type deploymentScale struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Replicas  int32  `json:"replicas"`
}
type deploymentRollback struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Revision  string `json:"revision"`
}
type deploymentImage struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Container string `json:"container"`
	Image     string `json:"image"`
}

func deploymentTargetFromQuery(c *gin.Context) (string, string, bool) {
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
func writeDeployment(c *gin.Context, value interface{}, err error) {
	if err == nil {
		c.JSON(http.StatusOK, value)
		return
	}
	switch {
	case errors.Is(err, services.ErrKubernetesUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrDeploymentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
}

func (h *DeploymentHandler) List(c *gin.Context) {
	ns, name := c.Query("namespace"), c.Query("name")
	if name != "" && ns != "" {
		result, err := h.Service.Get(c.Request.Context(), ns, name)
		writeDeployment(c, result, err)
		return
	}
	result, err := h.Service.List(c.Request.Context(), ns)
	writeDeployment(c, gin.H{"items": result}, err)
}
func (h *DeploymentHandler) Create(c *gin.Context) {
	var in services.DeploymentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deployment payload"})
		return
	}
	result, err := h.Service.Create(c.Request.Context(), in)
	if err == nil {
		c.JSON(http.StatusCreated, result)
		return
	}
	writeDeployment(c, nil, err)
}
func (h *DeploymentHandler) Update(c *gin.Context) {
	var in services.DeploymentInput
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return
	}
	result, err := h.Service.Update(c.Request.Context(), in)
	writeDeployment(c, result, err)
}
func (h *DeploymentHandler) Delete(c *gin.Context) {
	ns, name, ok := deploymentTargetFromQuery(c)
	if !ok {
		return
	}
	if err := h.Service.Delete(c.Request.Context(), ns, name); err != nil {
		writeDeployment(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}
func (h *DeploymentHandler) Scale(c *gin.Context) {
	var in deploymentScale
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" || in.Replicas < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace, name and non-negative replicas are required"})
		return
	}
	result, err := h.Service.Scale(c.Request.Context(), in.Namespace, in.Name, in.Replicas)
	writeDeployment(c, result, err)
}
func (h *DeploymentHandler) Restart(c *gin.Context) {
	var in deploymentTarget
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace and name are required"})
		return
	}
	result, err := h.Service.Restart(c.Request.Context(), in.Namespace, in.Name)
	writeDeployment(c, result, err)
}
func (h *DeploymentHandler) Rollout(c *gin.Context) {
	ns, name, ok := deploymentTargetFromQuery(c)
	if !ok {
		return
	}
	result, err := h.Service.Rollout(c.Request.Context(), ns, name)
	writeDeployment(c, result, err)
}
func (h *DeploymentHandler) History(c *gin.Context) {
	ns, name, ok := deploymentTargetFromQuery(c)
	if !ok {
		return
	}
	result, err := h.Service.History(c.Request.Context(), ns, name)
	writeDeployment(c, gin.H{"items": result}, err)
}
func (h *DeploymentHandler) Rollback(c *gin.Context) {
	var in deploymentRollback
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" || in.Revision == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace, name and revision are required"})
		return
	}
	result, err := h.Service.Rollback(c.Request.Context(), in.Namespace, in.Name, in.Revision)
	writeDeployment(c, result, err)
}
func (h *DeploymentHandler) Image(c *gin.Context) {
	var in deploymentImage
	if err := c.ShouldBindJSON(&in); err != nil || in.Namespace == "" || in.Name == "" || in.Image == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "namespace, name and image are required"})
		return
	}
	result, err := h.Service.UpdateImage(c.Request.Context(), in.Namespace, in.Name, in.Container, in.Image)
	writeDeployment(c, result, err)
}
