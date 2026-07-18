package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"github.com/yashs/kubepilotgo/internal/utils"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var ErrKubernetesUnavailable = errors.New("kubernetes client unavailable")

type ClusterService struct {
	client *kubernetes.Clients
	cache  *utils.Cache
	Scope  *ClusterScope
}

func NewClusterService(client *kubernetes.Clients, cache *utils.Cache, scope *ClusterScope) *ClusterService {
	return &ClusterService{client: client, cache: cache, Scope: scope}
}

func (s *ClusterService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

func (s *ClusterService) Info(ctx context.Context) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	version, err := client.Clientset.Discovery().ServerVersion()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"version": version.GitVersion, "platform": version.Platform, "goVersion": version.GoVersion}, nil
}

func (s *ClusterService) ListNamespaces(ctx context.Context) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	const key = "k8s:namespaces"
	if raw, ok := s.cache.Get(ctx, key); ok {
		var cached map[string]interface{}
		if json.Unmarshal([]byte(raw), &cached) == nil {
			return cached, nil
		}
	}
	list, err := client.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, namespace := range list.Items {
		items = append(items, map[string]interface{}{"name": namespace.Name, "status": string(namespace.Status.Phase), "age": namespace.CreationTimestamp.Time})
	}
	result := map[string]interface{}{"items": items}
	if data, err := json.Marshal(result); err == nil {
		s.cache.Set(ctx, key, string(data), 10*time.Second)
	}
	return result, nil
}

func (s *ClusterService) ListPods(ctx context.Context, namespace string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, pod := range list.Items {
		ready, restarts := 0, int32(0)
		for _, status := range pod.Status.ContainerStatuses {
			if status.Ready {
				ready++
			}
			restarts += status.RestartCount
		}
		items = append(items, map[string]interface{}{
			"name": pod.Name, "namespace": pod.Namespace, "phase": string(pod.Status.Phase),
			"ready": ready, "total": len(pod.Status.ContainerStatuses), "restarts": restarts,
			"node": pod.Spec.NodeName, "age": pod.CreationTimestamp.Time,
		})
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *ClusterService) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	return client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (s *ClusterService) ListDeployments(ctx context.Context, namespace string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, deployment := range list.Items {
		items = append(items, map[string]interface{}{
			"name": deployment.Name, "namespace": deployment.Namespace, "ready": deployment.Status.ReadyReplicas,
			"desired": deployment.Status.Replicas, "available": deployment.Status.AvailableReplicas,
			"age": deployment.CreationTimestamp.Time,
		})
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *ClusterService) GetDeployment(ctx context.Context, namespace, name string) (*appsv1.Deployment, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	return client.Clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (s *ClusterService) ListServices(ctx context.Context, namespace string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, service := range list.Items {
		ports := make([]map[string]interface{}, 0, len(service.Spec.Ports))
		for _, port := range service.Spec.Ports {
			ports = append(ports, map[string]interface{}{"name": port.Name, "port": port.Port, "protocol": port.Protocol})
		}
		items = append(items, map[string]interface{}{
			"name": service.Name, "namespace": service.Namespace, "type": string(service.Spec.Type),
			"clusterIP": service.Spec.ClusterIP, "ports": ports, "age": service.CreationTimestamp.Time,
		})
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *ClusterService) GetConfigMap(ctx context.Context, namespace, name string) (*corev1.ConfigMap, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	return client.Clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (s *ClusterService) ListNodes(ctx context.Context) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, node := range list.Items {
		ready := "Unknown"
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady {
				ready = string(condition.Status)
				break
			}
		}
		items = append(items, map[string]interface{}{
			"name":             node.Name,
			"ready":            ready,
			"version":          node.Status.NodeInfo.KubeletVersion,
			"osImage":          node.Status.NodeInfo.OSImage,
			"containerRuntime": node.Status.NodeInfo.ContainerRuntimeVersion,
			"age":              node.CreationTimestamp.Time,
		})
	}
	return map[string]interface{}{"items": items}, nil
}
