package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

var ErrVPAUnavailable = errors.New("vertical pod autoscaler CRD is unavailable")

type ScalingService struct {
	client *kubernetes.Clients
	Scope  *ClusterScope
}

func NewScalingService(client *kubernetes.Clients, scope *ClusterScope) *ScalingService {
	return &ScalingService{client: client, Scope: scope}
}

func (s *ScalingService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

type HPAInput struct {
	Namespace   string                     `json:"namespace"`
	Name        string                     `json:"name"`
	TargetName  string                     `json:"targetName"`
	MinReplicas *int32                     `json:"minReplicas"`
	MaxReplicas int32                      `json:"maxReplicas"`
	Metrics     []autoscalingv2.MetricSpec `json:"metrics,omitempty"`
}

func hpaItem(h autoscalingv2.HorizontalPodAutoscaler) map[string]interface{} {
	return map[string]interface{}{"name": h.Name, "namespace": h.Namespace, "targetName": h.Spec.ScaleTargetRef.Name, "targetKind": h.Spec.ScaleTargetRef.Kind, "minReplicas": h.Spec.MinReplicas, "maxReplicas": h.Spec.MaxReplicas, "currentReplicas": h.Status.CurrentReplicas, "desiredReplicas": h.Status.DesiredReplicas, "metrics": h.Spec.Metrics, "createdAt": h.CreationTimestamp.Time}
}
func (s *ScalingService) ListHPA(ctx context.Context, namespace string) ([]map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	if namespace == "" || namespace == "all" {
		namespace = metav1.NamespaceAll
	}
	list, err := c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, h := range list.Items {
		items = append(items, hpaItem(h))
	}
	return items, nil
}
func (s *ScalingService) GetHPA(ctx context.Context, namespace, name string) (map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	h, err := c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return hpaItem(*h), nil
}
func (s *ScalingService) CreateHPA(ctx context.Context, in HPAInput) (map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	if in.Namespace == "" || in.Name == "" || in.TargetName == "" || in.MaxReplicas < 1 {
		return nil, errors.New("namespace, name, targetName and maxReplicas are required")
	}
	h := &autoscalingv2.HorizontalPodAutoscaler{ObjectMeta: metav1.ObjectMeta{Name: in.Name, Namespace: in.Namespace}, Spec: autoscalingv2.HorizontalPodAutoscalerSpec{ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{APIVersion: "apps/v1", Kind: "Deployment", Name: in.TargetName}, MinReplicas: in.MinReplicas, MaxReplicas: in.MaxReplicas, Metrics: in.Metrics}}
	created, err := c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(in.Namespace).Create(ctx, h, metav1.CreateOptions{})
	if err != nil {
		return nil, err
	}
	return hpaItem(*created), nil
}
func (s *ScalingService) UpdateHPA(ctx context.Context, in HPAInput) (map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	h, err := c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(in.Namespace).Get(ctx, in.Name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	if in.MinReplicas != nil {
		h.Spec.MinReplicas = in.MinReplicas
	}
	if in.MaxReplicas > 0 {
		h.Spec.MaxReplicas = in.MaxReplicas
	}
	if in.TargetName != "" {
		h.Spec.ScaleTargetRef.Name = in.TargetName
	}
	if in.Metrics != nil {
		h.Spec.Metrics = in.Metrics
	}
	updated, err := c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(in.Namespace).Update(ctx, h, metav1.UpdateOptions{})
	if err != nil {
		return nil, err
	}
	return hpaItem(*updated), nil
}
func (s *ScalingService) DeleteHPA(ctx context.Context, namespace, name string) error {
	c, err := s.clients(ctx)
	if err != nil {
		return err
	}
	return c.Clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

var vpaGVR = schema.GroupVersionResource{Group: "autoscaling.k8s.io", Version: "v1", Resource: "verticalpodautoscalers"}

func (s *ScalingService) vpas(ctx context.Context, namespace string, name string) (interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	dc, err := dynamic.NewForConfig(c.Rest)
	if err != nil {
		return nil, ErrVPAUnavailable
	}
	resource := dc.Resource(vpaGVR).Namespace(namespace)
	if name != "" {
		item, err := resource.Get(ctx, name, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			return nil, ErrVPAUnavailable
		}
		if err != nil {
			return nil, ErrVPAUnavailable
		}
		return item.UnstructuredContent(), nil
	}
	list, err := resource.List(ctx, metav1.ListOptions{})
	if apierrors.IsNotFound(err) || isVPAUnavailable(err) {
		return nil, ErrVPAUnavailable
	}
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, item := range list.Items {
		items = append(items, item.UnstructuredContent())
	}
	return items, nil
}
func isVPAUnavailable(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "could not find the requested resource") || strings.Contains(err.Error(), "the server could not find"))
}
func (s *ScalingService) ListVPA(ctx context.Context, namespace string) (interface{}, error) {
	if namespace == "" || namespace == "all" {
		namespace = metav1.NamespaceAll
	}
	return s.vpas(ctx, namespace, "")
}
func (s *ScalingService) GetVPA(ctx context.Context, namespace, name string) (interface{}, error) {
	return s.vpas(ctx, namespace, name)
}

func (s *ScalingService) ClusterAutoscalerStatus(ctx context.Context) (map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	result := map[string]interface{}{"available": false}
	cm, cmErr := c.Clientset.CoreV1().ConfigMaps("kube-system").Get(ctx, "cluster-autoscaler-status", metav1.GetOptions{})
	if cmErr == nil {
		result["available"] = true
		result["source"] = "configmap"
		result["status"] = cm.Data
		return result, nil
	}
	deps, depErr := c.Clientset.AppsV1().Deployments("kube-system").List(ctx, metav1.ListOptions{})
	if depErr != nil {
		return result, nil
	}
	for _, d := range deps.Items {
		if strings.Contains(d.Name, "cluster-autoscaler") {
			result["available"] = true
			result["source"] = "deployment"
			result["name"] = d.Name
			result["readyReplicas"] = d.Status.ReadyReplicas
			result["desiredReplicas"] = deploymentReplicas(d)
			return result, nil
		}
	}
	return result, nil
}
func deploymentReplicas(d appsv1.Deployment) int32 {
	if d.Spec.Replicas == nil {
		return 1
	}
	return *d.Spec.Replicas
}

// Keep unstructured imported in this service for a compile-time compatibility check with dynamic VPA responses.
var _ = unstructured.Unstructured{}
var _ = fmt.Sprintf
