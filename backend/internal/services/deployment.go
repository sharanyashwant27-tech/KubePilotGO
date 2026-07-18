package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var ErrDeploymentNotFound = errors.New("deployment not found")

type DeploymentService struct {
	client *kubernetes.Clients
	Scope  *ClusterScope
}

func NewDeploymentService(client *kubernetes.Clients, scope *ClusterScope) *DeploymentService {
	return &DeploymentService{client: client, Scope: scope}
}

func (s *DeploymentService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

type DeploymentItem struct {
	Name, Namespace, Image                          string
	Ready, Desired, Available, Updated, Unavailable int32
	CreatedAt                                       time.Time `json:"createdAt"`
}

type DeploymentInput struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Replicas  *int32 `json:"replicas"`
	Container string `json:"container,omitempty"`
}

func deploymentItem(d appsv1.Deployment) DeploymentItem {
	image := ""
	if len(d.Spec.Template.Spec.Containers) > 0 {
		image = d.Spec.Template.Spec.Containers[0].Image
	}
	return DeploymentItem{Name: d.Name, Namespace: d.Namespace, Image: image, Ready: d.Status.ReadyReplicas, Desired: derefReplicas(d.Spec.Replicas), Available: d.Status.AvailableReplicas, Updated: d.Status.UpdatedReplicas, Unavailable: d.Status.UnavailableReplicas, CreatedAt: d.CreationTimestamp.Time}
}
func derefReplicas(v *int32) int32 {
	if v == nil {
		return 1
	}
	return *v
}

func (s *DeploymentService) List(ctx context.Context, namespace string) ([]DeploymentItem, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	if namespace == "" || namespace == "all" {
		namespace = metav1.NamespaceAll
	}
	list, err := c.Clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := make([]DeploymentItem, 0, len(list.Items))
	for _, d := range list.Items {
		items = append(items, deploymentItem(d))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Namespace == items[j].Namespace && items[i].Name < items[j].Name || items[i].Namespace < items[j].Namespace
	})
	return items, nil
}

func (s *DeploymentService) Get(ctx context.Context, namespace, name string) (DeploymentItem, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return DeploymentItem{}, err
	}
	d, err := c.Clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	return deploymentItem(*d), nil
}

func (s *DeploymentService) Create(ctx context.Context, in DeploymentInput) (DeploymentItem, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return DeploymentItem{}, err
	}
	if in.Namespace == "" || in.Name == "" || in.Image == "" {
		return DeploymentItem{}, errors.New("namespace, name and image are required")
	}
	replicas := int32(1)
	if in.Replicas != nil {
		replicas = *in.Replicas
	}
	if replicas < 0 {
		return DeploymentItem{}, errors.New("replicas must be non-negative")
	}
	labels := map[string]string{"app": in.Name}
	d := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: in.Name, Namespace: in.Namespace, Labels: labels}, Spec: appsv1.DeploymentSpec{Replicas: &replicas, Selector: &metav1.LabelSelector{MatchLabels: labels}, Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: labels}, Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: in.Image}}}}}}
	created, err := c.Clientset.AppsV1().Deployments(in.Namespace).Create(ctx, d, metav1.CreateOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	return deploymentItem(*created), nil
}

func (s *DeploymentService) Update(ctx context.Context, in DeploymentInput) (DeploymentItem, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return DeploymentItem{}, err
	}
	d, err := c.Clientset.AppsV1().Deployments(in.Namespace).Get(ctx, in.Name, metav1.GetOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	if in.Replicas != nil {
		if *in.Replicas < 0 {
			return DeploymentItem{}, errors.New("replicas must be non-negative")
		}
		d.Spec.Replicas = in.Replicas
	}
	if in.Image != "" {
		if err := setImage(d, in.Container, in.Image); err != nil {
			return DeploymentItem{}, err
		}
	}
	updated, err := c.Clientset.AppsV1().Deployments(in.Namespace).Update(ctx, d, metav1.UpdateOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	return deploymentItem(*updated), nil
}

func (s *DeploymentService) Delete(ctx context.Context, namespace, name string) error {
	c, err := s.clients(ctx)
	if err != nil {
		return err
	}
	return mapDeploymentError(c.Clientset.AppsV1().Deployments(namespace).Delete(ctx, name, metav1.DeleteOptions{}))
}

func (s *DeploymentService) Scale(ctx context.Context, namespace, name string, replicas int32) (DeploymentItem, error) {
	return s.Update(ctx, DeploymentInput{Namespace: namespace, Name: name, Replicas: &replicas})
}

func (s *DeploymentService) Restart(ctx context.Context, namespace, name string) (DeploymentItem, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return DeploymentItem{}, err
	}
	d, err := c.Clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	if d.Spec.Template.Annotations == nil {
		d.Spec.Template.Annotations = map[string]string{}
	}
	d.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = time.Now().UTC().Format(time.RFC3339)
	updated, err := c.Clientset.AppsV1().Deployments(namespace).Update(ctx, d, metav1.UpdateOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	return deploymentItem(*updated), nil
}

func (s *DeploymentService) UpdateImage(ctx context.Context, namespace, name, container, image string) (DeploymentItem, error) {
	return s.Update(ctx, DeploymentInput{Namespace: namespace, Name: name, Container: container, Image: image})
}

func setImage(d *appsv1.Deployment, container, image string) error {
	for i := range d.Spec.Template.Spec.Containers {
		if container == "" || d.Spec.Template.Spec.Containers[i].Name == container {
			d.Spec.Template.Spec.Containers[i].Image = image
			return nil
		}
	}
	return fmt.Errorf("container %q not found", container)
}

func (s *DeploymentService) Rollout(ctx context.Context, namespace, name string) (map[string]interface{}, error) {
	item, err := s.Get(ctx, namespace, name)
	if err != nil {
		return nil, err
	}
	status := "progressing"
	if item.Desired == item.Updated && item.Desired == item.Available {
		status = "complete"
	}
	return map[string]interface{}{"status": status, "ready": item.Ready, "desired": item.Desired, "updated": item.Updated, "available": item.Available, "unavailable": item.Unavailable}, nil
}

func (s *DeploymentService) History(ctx context.Context, namespace, name string) ([]map[string]interface{}, error) {
	c, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := c.Clientset.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	items := []map[string]interface{}{}
	for _, rs := range list.Items {
		for _, owner := range rs.OwnerReferences {
			if owner.Controller != nil && *owner.Controller && owner.Kind == "Deployment" && owner.Name == name {
				items = append(items, map[string]interface{}{"name": rs.Name, "revision": rs.Annotations["deployment.kubernetes.io/revision"], "replicas": derefReplicas(rs.Spec.Replicas), "ready": rs.Status.ReadyReplicas, "createdAt": rs.CreationTimestamp.Time})
			}
		}
	}
	sort.Slice(items, func(i, j int) bool { return fmt.Sprint(items[i]["revision"]) > fmt.Sprint(items[j]["revision"]) })
	return items, nil
}

func (s *DeploymentService) Rollback(ctx context.Context, namespace, name, revision string) (DeploymentItem, error) {
	history, err := s.History(ctx, namespace, name)
	if err != nil {
		return DeploymentItem{}, err
	}
	var rsName string
	for _, entry := range history {
		if fmt.Sprint(entry["revision"]) == revision {
			rsName = fmt.Sprint(entry["name"])
			break
		}
	}
	if rsName == "" {
		return DeploymentItem{}, fmt.Errorf("revision %q not found", revision)
	}
	c, err := s.clients(ctx)
	if err != nil {
		return DeploymentItem{}, err
	}
	rs, err := c.Clientset.AppsV1().ReplicaSets(namespace).Get(ctx, rsName, metav1.GetOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	d, err := c.Clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	d.Spec.Template = rs.Spec.Template
	if d.Spec.Template.Annotations == nil {
		d.Spec.Template.Annotations = map[string]string{}
	}
	d.Spec.Template.Annotations["kubepilotgo.io/rollback-to-revision"] = strings.TrimSpace(revision)
	updated, err := c.Clientset.AppsV1().Deployments(namespace).Update(ctx, d, metav1.UpdateOptions{})
	if err != nil {
		return DeploymentItem{}, mapDeploymentError(err)
	}
	return deploymentItem(*updated), nil
}

func mapDeploymentError(err error) error {
	if apierrors.IsNotFound(err) {
		return ErrDeploymentNotFound
	}
	return err
}
