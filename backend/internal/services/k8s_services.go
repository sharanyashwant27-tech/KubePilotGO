package services

import (
	"context"
	"fmt"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type ServiceService struct {
	Client *kubernetes.Clients
	Scope  *ClusterScope
}

func NewServiceService(client *kubernetes.Clients, scope *ClusterScope) *ServiceService {
	return &ServiceService{Client: client, Scope: scope}
}

func (s *ServiceService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.Client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.Client, nil
}

func (s *ServiceService) List(ctx context.Context, namespace string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, svc := range list.Items {
		items = append(items, summarizeService(svc))
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *ServiceService) Get(ctx context.Context, namespace, name string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	svc, err := client.Clientset.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	out := summarizeService(*svc)
	out["selector"] = svc.Spec.Selector
	out["ports"] = svc.Spec.Ports
	out["labels"] = svc.Labels
	out["annotations"] = svc.Annotations
	endpoints, err := client.Clientset.CoreV1().Endpoints(namespace).Get(ctx, name, metav1.GetOptions{})
	if err == nil {
		ready := 0
		notReady := 0
		for _, subset := range endpoints.Subsets {
			ready += len(subset.Addresses)
			notReady += len(subset.NotReadyAddresses)
		}
		out["endpoints"] = map[string]interface{}{"ready": ready, "notReady": notReady}
	}
	return out, nil
}

type UpsertServiceInput struct {
	Namespace string            `json:"namespace"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Selector  map[string]string `json:"selector"`
	Ports     []ServicePortIn   `json:"ports"`
}

type ServicePortIn struct {
	Name       string `json:"name"`
	Port       int32  `json:"port"`
	TargetPort int32  `json:"targetPort"`
	Protocol   string `json:"protocol"`
	NodePort   int32  `json:"nodePort"`
}

func (s *ServiceService) Create(ctx context.Context, in UpsertServiceInput) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	svc, err := buildService(in)
	if err != nil {
		return nil, err
	}
	created, err := client.Clientset.CoreV1().Services(in.Namespace).Create(ctx, svc, metav1.CreateOptions{})
	if err != nil {
		return nil, err
	}
	return summarizeService(*created), nil
}

func (s *ServiceService) Update(ctx context.Context, in UpsertServiceInput) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	existing, err := client.Clientset.CoreV1().Services(in.Namespace).Get(ctx, in.Name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	svc, err := buildService(in)
	if err != nil {
		return nil, err
	}
	existing.Spec.Selector = svc.Spec.Selector
	existing.Spec.Type = svc.Spec.Type
	existing.Spec.Ports = svc.Spec.Ports
	updated, err := client.Clientset.CoreV1().Services(in.Namespace).Update(ctx, existing, metav1.UpdateOptions{})
	if err != nil {
		return nil, err
	}
	return summarizeService(*updated), nil
}

func (s *ServiceService) Delete(ctx context.Context, namespace, name string) error {
	client, err := s.clients(ctx)
	if err != nil {
		return err
	}
	return client.Clientset.CoreV1().Services(namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

func buildService(in UpsertServiceInput) (*corev1.Service, error) {
	if in.Namespace == "" || in.Name == "" {
		return nil, fmt.Errorf("namespace and name required")
	}
	if len(in.Ports) == 0 {
		return nil, fmt.Errorf("at least one port required")
	}
	svcType := corev1.ServiceTypeClusterIP
	if in.Type != "" {
		svcType = corev1.ServiceType(in.Type)
	}
	ports := make([]corev1.ServicePort, 0, len(in.Ports))
	for _, p := range in.Ports {
		protocol := corev1.ProtocolTCP
		if p.Protocol != "" {
			protocol = corev1.Protocol(p.Protocol)
		}
		target := p.TargetPort
		if target == 0 {
			target = p.Port
		}
		sp := corev1.ServicePort{
			Name:       p.Name,
			Port:       p.Port,
			TargetPort: intstr.FromInt32(target),
			Protocol:   protocol,
		}
		if p.NodePort > 0 {
			sp.NodePort = p.NodePort
		}
		ports = append(ports, sp)
	}
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: in.Name, Namespace: in.Namespace},
		Spec: corev1.ServiceSpec{
			Type:     svcType,
			Selector: in.Selector,
			Ports:    ports,
		},
	}, nil
}

func summarizeService(svc corev1.Service) map[string]interface{} {
	ports := make([]string, 0, len(svc.Spec.Ports))
	for _, p := range svc.Spec.Ports {
		ports = append(ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
	}
	return map[string]interface{}{
		"name":      svc.Name,
		"namespace": svc.Namespace,
		"type":      string(svc.Spec.Type),
		"clusterIP": svc.Spec.ClusterIP,
		"ports":     ports,
		"selector":  svc.Spec.Selector,
		"createdAt": svc.CreationTimestamp.Time,
	}
}
