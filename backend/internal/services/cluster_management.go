package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"github.com/yashs/kubepilotgo/internal/models"
	"github.com/yashs/kubepilotgo/internal/repository"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"gorm.io/gorm"
)

var (
	ErrClusterNotFound = errors.New("cluster not found")
	ErrClusterExists   = errors.New("cluster already exists")
)

type ClusterManagementService struct {
	repo *repository.ClusterRepository
}

func NewClusterManagementService(repo *repository.ClusterRepository) *ClusterManagementService {
	return &ClusterManagementService{repo: repo}
}

type AddClusterInput struct {
	Name       string `json:"name" binding:"required"`
	KubeConfig string `json:"kubeconfig" binding:"required"`
	Context    string `json:"context"`
}

type ImportClusterInput struct {
	KubeConfig string `json:"kubeconfig" binding:"required"`
	NamePrefix string `json:"namePrefix"`
}

func (s *ClusterManagementService) List() ([]map[string]interface{}, error) {
	items, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(items))
	for _, c := range items {
		out = append(out, clusterSummary(c))
	}
	return out, nil
}

func (s *ClusterManagementService) Add(input AddClusterInput) (map[string]interface{}, error) {
	if _, err := s.repo.FindByName(input.Name); err == nil {
		return nil, ErrClusterExists
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	clients, contextName, server, err := kubernetes.NewFromKubeconfig([]byte(input.KubeConfig), input.Context)
	if err != nil {
		return nil, fmt.Errorf("invalid kubeconfig: %w", err)
	}
	_ = clients

	cluster := &models.Cluster{
		Name:       input.Name,
		Server:     server,
		Context:    contextName,
		KubeConfig: input.KubeConfig,
		Source:     "manual",
		LastStatus: "unknown",
	}
	if err := s.repo.Create(cluster); err != nil {
		return nil, err
	}
	status, _ := s.refreshStatus(cluster)
	return status, nil
}

func (s *ClusterManagementService) Import(input ImportClusterInput) ([]map[string]interface{}, error) {
	contexts, current, err := kubernetes.ListContexts([]byte(input.KubeConfig))
	if err != nil {
		return nil, fmt.Errorf("invalid kubeconfig: %w", err)
	}
	if len(contexts) == 0 {
		return nil, fmt.Errorf("kubeconfig has no contexts")
	}

	created := make([]map[string]interface{}, 0, len(contexts))
	prefix := input.NamePrefix
	for _, ctxName := range contexts {
		name := ctxName
		if prefix != "" {
			name = prefix + "-" + ctxName
		}
		if _, err := s.repo.FindByName(name); err == nil {
			continue
		} else if err != gorm.ErrRecordNotFound {
			return created, err
		}
		clients, resolvedCtx, server, err := kubernetes.NewFromKubeconfig([]byte(input.KubeConfig), ctxName)
		if err != nil {
			continue
		}
		_ = clients
		cluster := &models.Cluster{
			Name:       name,
			Server:     server,
			Context:    resolvedCtx,
			KubeConfig: input.KubeConfig,
			Source:     "import",
			LastStatus: "unknown",
		}
		if current != "" && ctxName == current {
			cluster.LastStatus = "imported-current"
		}
		if err := s.repo.Create(cluster); err != nil {
			return created, err
		}
		summary, _ := s.refreshStatus(cluster)
		created = append(created, summary)
	}
	if len(created) == 0 {
		return nil, fmt.Errorf("no new clusters imported (all contexts may already exist)")
	}
	return created, nil
}

func (s *ClusterManagementService) Remove(id uint) error {
	if _, err := s.repo.Get(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrClusterNotFound
		}
		return err
	}
	return s.repo.Delete(id)
}

func (s *ClusterManagementService) Detail(id uint) (map[string]interface{}, error) {
	cluster, err := s.repo.Get(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClusterNotFound
		}
		return nil, err
	}
	return s.buildDetail(cluster)
}

func (s *ClusterManagementService) Health(id uint) (map[string]interface{}, error) {
	detail, err := s.Detail(id)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"id":     detail["id"],
		"name":   detail["name"],
		"health": detail["health"],
		"status": detail["status"],
	}, nil
}

func (s *ClusterManagementService) Version(id uint) (map[string]interface{}, error) {
	detail, err := s.Detail(id)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"id":      detail["id"],
		"name":    detail["name"],
		"version": detail["version"],
	}, nil
}

func (s *ClusterManagementService) APIServer(id uint) (map[string]interface{}, error) {
	detail, err := s.Detail(id)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"id":        detail["id"],
		"name":      detail["name"],
		"apiServer": detail["apiServer"],
	}, nil
}

func (s *ClusterManagementService) Certificates(id uint) (map[string]interface{}, error) {
	detail, err := s.Detail(id)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"id":            detail["id"],
		"name":          detail["name"],
		"certificates":  detail["certificates"],
	}, nil
}

func (s *ClusterManagementService) Namespaces(id uint) (map[string]interface{}, error) {
	cluster, err := s.repo.Get(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClusterNotFound
		}
		return nil, err
	}
	clients, _, _, err := kubernetes.NewFromKubeconfig([]byte(cluster.KubeConfig), cluster.Context)
	if err != nil {
		return nil, err
	}
	list, err := clients.Clientset.CoreV1().Namespaces().List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, ns := range list.Items {
		items = append(items, map[string]interface{}{
			"name":   ns.Name,
			"status": string(ns.Status.Phase),
			"age":    ns.CreationTimestamp.Time,
		})
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *ClusterManagementService) refreshStatus(cluster *models.Cluster) (map[string]interface{}, error) {
	detail, err := s.buildDetail(cluster)
	if err != nil {
		now := time.Now()
		cluster.LastStatus = "unreachable"
		cluster.LastCheckedAt = &now
		_ = s.repo.Update(cluster)
		return clusterSummary(*cluster), err
	}
	now := time.Now()
	if status, ok := detail["status"].(string); ok {
		cluster.LastStatus = status
	}
	cluster.LastCheckedAt = &now
	_ = s.repo.Update(cluster)
	return detail, nil
}

func (s *ClusterManagementService) buildDetail(cluster *models.Cluster) (map[string]interface{}, error) {
	clients, _, server, err := kubernetes.NewFromKubeconfig([]byte(cluster.KubeConfig), cluster.Context)
	result := clusterSummary(*cluster)
	result["server"] = server

	certs, certErr := kubernetes.CertificateExpiry([]byte(cluster.KubeConfig), cluster.Context)
	if certErr == nil {
		result["certificates"] = certs
	} else {
		result["certificates"] = []kubernetes.CertInfo{}
	}

	apiServer := map[string]interface{}{
		"url":     server,
		"reachable": false,
		"latencyMs": nil,
	}
	if err != nil {
		result["status"] = "unreachable"
		result["health"] = map[string]interface{}{
			"overall": "critical",
			"message": err.Error(),
		}
		result["version"] = nil
		result["apiServer"] = apiServer
		return result, nil
	}

	start := time.Now()
	version, verErr := clients.Clientset.Discovery().ServerVersion()
	latency := time.Since(start).Milliseconds()
	apiServer["latencyMs"] = latency

	if verErr != nil {
		apiServer["reachable"] = false
		result["status"] = "unreachable"
		result["health"] = map[string]interface{}{
			"overall": "critical",
			"message": verErr.Error(),
		}
		result["version"] = nil
		result["apiServer"] = apiServer
		return result, nil
	}

	apiServer["reachable"] = true
	result["version"] = map[string]interface{}{
		"gitVersion": version.GitVersion,
		"platform":   version.Platform,
		"goVersion":  version.GoVersion,
		"major":      version.Major,
		"minor":      version.Minor,
	}

	nodes, nodeErr := clients.Clientset.CoreV1().Nodes().List(context.Background(), metav1.ListOptions{})
	ready, notReady := 0, 0
	if nodeErr == nil {
		for _, n := range nodes.Items {
			isReady := false
			for _, c := range n.Status.Conditions {
				if c.Type == "Ready" && c.Status == "True" {
					isReady = true
					break
				}
			}
			if isReady {
				ready++
			} else {
				notReady++
			}
		}
	}

	overall := "healthy"
	message := "API server reachable"
	if notReady > 0 {
		overall = "warning"
		message = fmt.Sprintf("%d node(s) not ready", notReady)
	}
	for _, cert := range certs {
		if cert.Expired {
			overall = "critical"
			message = "certificate expired"
			break
		}
		if cert.DaysLeft < 30 && overall != "critical" {
			overall = "warning"
			message = fmt.Sprintf("certificate expires in %d days", cert.DaysLeft)
		}
	}

	result["status"] = overall
	result["health"] = map[string]interface{}{
		"overall":       overall,
		"message":       message,
		"nodesReady":    ready,
		"nodesNotReady": notReady,
		"nodesTotal":    ready + notReady,
	}
	result["apiServer"] = apiServer
	return result, nil
}

func clusterSummary(c models.Cluster) map[string]interface{} {
	return map[string]interface{}{
		"id":            c.ID,
		"name":          c.Name,
		"server":        c.Server,
		"context":       c.Context,
		"source":        c.Source,
		"status":        c.LastStatus,
		"lastCheckedAt": c.LastCheckedAt,
		"createdAt":     c.CreatedAt,
		"updatedAt":     c.UpdatedAt,
	}
}
