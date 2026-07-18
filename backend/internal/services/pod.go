package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	syaml "sigs.k8s.io/yaml"
)

var (
	ErrNoControllerOwner  = errors.New("pod has no controlling owner; restart refused")
	ErrMetricsUnavailable = errors.New("metrics API unavailable")
	ErrPodNotFound        = errors.New("pod not found")
	ErrInvalidLogFilter   = errors.New("invalid log filter")
)

type PodService struct {
	client *kubernetes.Clients
	Scope  *ClusterScope
}

type PodLogOptions struct {
	Container    string
	TailLines    int64
	Previous     bool
	Timestamps   bool
	SinceSeconds *int64
	Filter       string
}

func NewPodService(client *kubernetes.Clients, scope *ClusterScope) *PodService {
	return &PodService{client: client, Scope: scope}
}

func (s *PodService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

type PodListOptions struct {
	Namespace string
	Search    string
	Phase     string
	Node      string
}

type PodListItem struct {
	Name            string    `json:"name"`
	Namespace       string    `json:"namespace"`
	Phase           string    `json:"phase"`
	Status          string    `json:"status"`
	Ready           string    `json:"ready"`
	ReadyCount      int       `json:"readyCount"`
	TotalContainers int       `json:"totalContainers"`
	Restarts        int32     `json:"restarts"`
	Owner           string    `json:"owner"`
	OwnerKind       string    `json:"ownerKind,omitempty"`
	OwnerName       string    `json:"ownerName,omitempty"`
	Node            string    `json:"node"`
	Age             time.Time `json:"age"`
	CreatedAt       time.Time `json:"createdAt"`
	IP              string    `json:"ip,omitempty"`
	QoSClass        string    `json:"qosClass,omitempty"`
}

type PodContainerDetail struct {
	Name         string            `json:"name"`
	Image        string            `json:"image"`
	Ready        bool              `json:"ready"`
	RestartCount int32             `json:"restartCount"`
	State        string            `json:"state"`
	StateReason  string            `json:"stateReason,omitempty"`
	Ports        []map[string]any  `json:"ports,omitempty"`
	Resources    map[string]string `json:"resources,omitempty"`
}

type PodDetail struct {
	PodListItem
	Labels      map[string]string    `json:"labels"`
	Annotations map[string]string    `json:"annotations"`
	Conditions  []map[string]any     `json:"conditions"`
	Containers  []PodContainerDetail `json:"containers"`
	OwnerRefs   []map[string]any     `json:"ownerReferences"`
	PodIP       string               `json:"podIP,omitempty"`
	HostIP      string               `json:"hostIP,omitempty"`
	StartTime   *time.Time           `json:"startTime,omitempty"`
	Message     string               `json:"message,omitempty"`
	Reason      string               `json:"reason,omitempty"`
}

type PodEventItem struct {
	Type      string    `json:"type"`
	Reason    string    `json:"reason"`
	Message   string    `json:"message"`
	Count     int32     `json:"count"`
	FirstTime time.Time `json:"firstTime"`
	LastTime  time.Time `json:"lastTime"`
	Source    string    `json:"source,omitempty"`
}

type PodContainerUsage struct {
	Name        string  `json:"name"`
	CPU         string  `json:"cpu"`
	CPUCores    float64 `json:"cpuCores"`
	Memory      string  `json:"memory"`
	MemoryBytes int64   `json:"memoryBytes"`
}

type PodUsage struct {
	Namespace  string              `json:"namespace"`
	Name       string              `json:"name"`
	Timestamp  time.Time           `json:"timestamp"`
	Window     string              `json:"window,omitempty"`
	Containers []PodContainerUsage `json:"containers"`
	Total      PodContainerUsage   `json:"total"`
}

type podMetricsPayload struct {
	Timestamp  time.Time `json:"timestamp"`
	Window     string    `json:"window"`
	Containers []struct {
		Name  string            `json:"name"`
		Usage map[string]string `json:"usage"`
	} `json:"containers"`
}

func (s *PodService) List(ctx context.Context, opts PodListOptions) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}

	ns := opts.Namespace
	if ns == "" || strings.EqualFold(ns, "all") {
		ns = metav1.NamespaceAll
	}

	list, err := client.Clientset.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	search := strings.ToLower(strings.TrimSpace(opts.Search))
	phase := strings.TrimSpace(opts.Phase)
	node := strings.TrimSpace(opts.Node)

	items := make([]PodListItem, 0, len(list.Items))
	for _, pod := range list.Items {
		item := summarizePod(pod)
		if search != "" {
			haystack := strings.ToLower(item.Name + " " + item.Namespace + " " + item.Owner + " " + item.Node)
			if !strings.Contains(haystack, search) {
				continue
			}
		}
		if phase != "" && !strings.EqualFold(item.Phase, phase) {
			continue
		}
		if node != "" && item.Node != node {
			continue
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Namespace == items[j].Namespace {
			return items[i].Name < items[j].Name
		}
		return items[i].Namespace < items[j].Namespace
	})

	return map[string]interface{}{"items": items, "total": len(items)}, nil
}

func (s *PodService) Get(ctx context.Context, namespace, name string) (*PodDetail, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, mapPodError(err)
	}
	detail := buildPodDetail(*pod)
	return &detail, nil
}

func (s *PodService) Logs(ctx context.Context, namespace, name string, options PodLogOptions) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	if options.TailLines <= 0 {
		options.TailLines = 200
	}
	opts := &corev1.PodLogOptions{
		Container:    options.Container,
		TailLines:    &options.TailLines,
		Previous:     options.Previous,
		Timestamps:   options.Timestamps,
		SinceSeconds: options.SinceSeconds,
	}
	req := client.Clientset.CoreV1().Pods(namespace).GetLogs(name, opts)
	stream, err := req.Stream(ctx)
	if err != nil {
		return nil, mapPodError(err)
	}
	defer stream.Close()
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil, err
	}
	text := string(data)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if options.Filter != "" {
		matcher, err := regexp.Compile(options.Filter)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidLogFilter, err)
		}
		filtered := make([]string, 0, len(lines))
		for _, line := range lines {
			if matcher.MatchString(line) {
				filtered = append(filtered, line)
			}
		}
		lines = filtered
		text = strings.Join(lines, "\n")
		if text != "" {
			text += "\n"
		}
	}
	return map[string]interface{}{
		"namespace": namespace,
		"name":      name,
		"container": options.Container,
		"lines":     lines,
		"raw":       text,
	}, nil
}

func (s *PodService) Delete(ctx context.Context, namespace, name string, gracePeriodSeconds *int64) error {
	client, err := s.clients(ctx)
	if err != nil {
		return err
	}
	opts := metav1.DeleteOptions{}
	if gracePeriodSeconds != nil {
		opts.GracePeriodSeconds = gracePeriodSeconds
	}
	err = client.Clientset.CoreV1().Pods(namespace).Delete(ctx, name, opts)
	return mapPodError(err)
}

func (s *PodService) Restart(ctx context.Context, namespace, name string) error {
	client, err := s.clients(ctx)
	if err != nil {
		return err
	}
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return mapPodError(err)
	}
	if !hasControllerOwner(pod.OwnerReferences) {
		return ErrNoControllerOwner
	}
	err = client.Clientset.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	return mapPodError(err)
}

func (s *PodService) YAML(ctx context.Context, namespace, name string) (string, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return "", err
	}
	pod, err := client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", mapPodError(err)
	}
	pod.ManagedFields = nil
	b, err := syaml.Marshal(pod)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *PodService) Events(ctx context.Context, namespace, name string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}

	// Ensure pod exists first for a clear 404.
	if _, err := client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{}); err != nil {
		return nil, mapPodError(err)
	}

	selector := fields.AndSelectors(
		fields.OneTermEqualSelector("involvedObject.name", name),
		fields.OneTermEqualSelector("involvedObject.namespace", namespace),
		fields.OneTermEqualSelector("involvedObject.kind", "Pod"),
	).String()

	list, err := client.Clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{
		FieldSelector: selector,
	})
	if err != nil {
		return nil, err
	}

	items := make([]PodEventItem, 0, len(list.Items))
	for _, event := range list.Items {
		items = append(items, PodEventItem{
			Type:      event.Type,
			Reason:    event.Reason,
			Message:   event.Message,
			Count:     event.Count,
			FirstTime: firstEventTime(event),
			LastTime:  eventTime(event),
			Source:    eventSource(event),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].LastTime.After(items[j].LastTime)
	})
	return map[string]interface{}{"items": items}, nil
}

func (s *PodService) Usage(ctx context.Context, namespace, name string) (*PodUsage, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("/apis/metrics.k8s.io/v1beta1/namespaces/%s/pods/%s", namespace, name)
	raw, err := client.Clientset.RESTClient().Get().AbsPath(path).DoRaw(ctx)
	if err != nil {
		if apierrors.IsNotFound(err) {
			// Distinguish missing pod metrics vs missing metrics API.
			if _, getErr := client.Clientset.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{}); getErr != nil {
				return nil, mapPodError(getErr)
			}
			return nil, ErrMetricsUnavailable
		}
		return nil, ErrMetricsUnavailable
	}

	var payload podMetricsPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("%w: parse metrics: %v", ErrMetricsUnavailable, err)
	}

	containers := make([]PodContainerUsage, 0, len(payload.Containers))
	totalCPU := resource.Quantity{}
	totalMem := resource.Quantity{}

	for _, c := range payload.Containers {
		cpuStr := c.Usage["cpu"]
		memStr := c.Usage["memory"]
		cpuQty, _ := resource.ParseQuantity(cpuStr)
		memQty, _ := resource.ParseQuantity(memStr)
		totalCPU.Add(cpuQty)
		totalMem.Add(memQty)
		containers = append(containers, PodContainerUsage{
			Name:        c.Name,
			CPU:         cpuStr,
			CPUCores:    quantityCPUCores(cpuQty),
			Memory:      memStr,
			MemoryBytes: memQty.Value(),
		})
	}

	return &PodUsage{
		Namespace:  namespace,
		Name:       name,
		Timestamp:  payload.Timestamp,
		Window:     payload.Window,
		Containers: containers,
		Total: PodContainerUsage{
			Name:        "total",
			CPU:         totalCPU.String(),
			CPUCores:    quantityCPUCores(totalCPU),
			Memory:      totalMem.String(),
			MemoryBytes: totalMem.Value(),
		},
	}, nil
}

func summarizePod(pod corev1.Pod) PodListItem {
	ready, total, restarts := podReadiness(pod)
	ownerKind, ownerName, owner := ownerInfo(pod.OwnerReferences)
	created := pod.CreationTimestamp.Time
	return PodListItem{
		Name:            pod.Name,
		Namespace:       pod.Namespace,
		Phase:           string(pod.Status.Phase),
		Status:          podStatus(pod),
		Ready:           fmt.Sprintf("%d/%d", ready, total),
		ReadyCount:      ready,
		TotalContainers: total,
		Restarts:        restarts,
		Owner:           owner,
		OwnerKind:       ownerKind,
		OwnerName:       ownerName,
		Node:            pod.Spec.NodeName,
		Age:             created,
		CreatedAt:       created,
		IP:              pod.Status.PodIP,
		QoSClass:        string(pod.Status.QOSClass),
	}
}

func buildPodDetail(pod corev1.Pod) PodDetail {
	item := summarizePod(pod)
	containers := make([]PodContainerDetail, 0, len(pod.Spec.Containers))
	statusByName := map[string]corev1.ContainerStatus{}
	for _, st := range pod.Status.ContainerStatuses {
		statusByName[st.Name] = st
	}
	for _, c := range pod.Spec.Containers {
		st := statusByName[c.Name]
		state, reason := containerState(st)
		ports := make([]map[string]any, 0, len(c.Ports))
		for _, p := range c.Ports {
			ports = append(ports, map[string]any{
				"name":          p.Name,
				"containerPort": p.ContainerPort,
				"protocol":      p.Protocol,
			})
		}
		resources := map[string]string{}
		if q := c.Resources.Requests.Cpu(); q != nil && !q.IsZero() {
			resources["cpuRequest"] = q.String()
		}
		if q := c.Resources.Requests.Memory(); q != nil && !q.IsZero() {
			resources["memoryRequest"] = q.String()
		}
		if q := c.Resources.Limits.Cpu(); q != nil && !q.IsZero() {
			resources["cpuLimit"] = q.String()
		}
		if q := c.Resources.Limits.Memory(); q != nil && !q.IsZero() {
			resources["memoryLimit"] = q.String()
		}
		containers = append(containers, PodContainerDetail{
			Name:         c.Name,
			Image:        c.Image,
			Ready:        st.Ready,
			RestartCount: st.RestartCount,
			State:        state,
			StateReason:  reason,
			Ports:        ports,
			Resources:    resources,
		})
	}

	conditions := make([]map[string]any, 0, len(pod.Status.Conditions))
	for _, cond := range pod.Status.Conditions {
		conditions = append(conditions, map[string]any{
			"type":               string(cond.Type),
			"status":             string(cond.Status),
			"reason":             cond.Reason,
			"message":            cond.Message,
			"lastTransitionTime": cond.LastTransitionTime.Time,
		})
	}

	ownerRefs := make([]map[string]any, 0, len(pod.OwnerReferences))
	for _, ref := range pod.OwnerReferences {
		ownerRefs = append(ownerRefs, map[string]any{
			"apiVersion": ref.APIVersion,
			"kind":       ref.Kind,
			"name":       ref.Name,
			"uid":        ref.UID,
			"controller": ref.Controller != nil && *ref.Controller,
		})
	}

	var start *time.Time
	if pod.Status.StartTime != nil {
		t := pod.Status.StartTime.Time
		start = &t
	}

	return PodDetail{
		PodListItem: item,
		Labels:      pod.Labels,
		Annotations: pod.Annotations,
		Conditions:  conditions,
		Containers:  containers,
		OwnerRefs:   ownerRefs,
		PodIP:       pod.Status.PodIP,
		HostIP:      pod.Status.HostIP,
		StartTime:   start,
		Message:     pod.Status.Message,
		Reason:      pod.Status.Reason,
	}
}

func podReadiness(pod corev1.Pod) (ready, total int, restarts int32) {
	total = len(pod.Spec.Containers)
	if len(pod.Status.ContainerStatuses) > 0 {
		for _, status := range pod.Status.ContainerStatuses {
			if status.Ready {
				ready++
			}
			restarts += status.RestartCount
		}
		if total == 0 {
			total = len(pod.Status.ContainerStatuses)
		}
	}
	return ready, total, restarts
}

func ownerInfo(refs []metav1.OwnerReference) (kind, name, display string) {
	var chosen *metav1.OwnerReference
	for i := range refs {
		ref := &refs[i]
		if ref.Controller != nil && *ref.Controller {
			chosen = ref
			break
		}
	}
	if chosen == nil && len(refs) > 0 {
		chosen = &refs[0]
	}
	if chosen == nil {
		return "", "", ""
	}
	return chosen.Kind, chosen.Name, chosen.Kind + "/" + chosen.Name
}

func hasControllerOwner(refs []metav1.OwnerReference) bool {
	for _, ref := range refs {
		if ref.Controller != nil && *ref.Controller {
			return true
		}
	}
	return false
}

func podStatus(pod corev1.Pod) string {
	for _, st := range pod.Status.ContainerStatuses {
		if st.State.Waiting != nil && st.State.Waiting.Reason != "" {
			return st.State.Waiting.Reason
		}
		if st.State.Terminated != nil && st.State.Terminated.Reason != "" {
			return st.State.Terminated.Reason
		}
	}
	for _, st := range pod.Status.InitContainerStatuses {
		if st.State.Waiting != nil && st.State.Waiting.Reason != "" {
			return "Init:" + st.State.Waiting.Reason
		}
		if st.State.Terminated != nil && st.State.Terminated.ExitCode != 0 {
			if st.State.Terminated.Reason != "" {
				return "Init:" + st.State.Terminated.Reason
			}
			return fmt.Sprintf("Init:ExitCode:%d", st.State.Terminated.ExitCode)
		}
	}
	if pod.DeletionTimestamp != nil {
		return "Terminating"
	}
	if pod.Status.Reason != "" {
		return pod.Status.Reason
	}
	return string(pod.Status.Phase)
}

func containerState(st corev1.ContainerStatus) (state, reason string) {
	switch {
	case st.State.Running != nil:
		return "Running", ""
	case st.State.Waiting != nil:
		return "Waiting", st.State.Waiting.Reason
	case st.State.Terminated != nil:
		return "Terminated", st.State.Terminated.Reason
	default:
		return "Unknown", ""
	}
}

func firstEventTime(event corev1.Event) time.Time {
	if !event.FirstTimestamp.IsZero() {
		return event.FirstTimestamp.Time
	}
	if !event.EventTime.IsZero() {
		return event.EventTime.Time
	}
	return event.CreationTimestamp.Time
}

func eventSource(event corev1.Event) string {
	parts := make([]string, 0, 2)
	if event.Source.Component != "" {
		parts = append(parts, event.Source.Component)
	}
	if event.Source.Host != "" {
		parts = append(parts, event.Source.Host)
	}
	if event.ReportingController != "" && len(parts) == 0 {
		parts = append(parts, event.ReportingController)
	}
	return strings.Join(parts, "/")
}

func quantityCPUCores(q resource.Quantity) float64 {
	return float64(q.MilliValue()) / 1000.0
}

func mapPodError(err error) error {
	if err == nil {
		return nil
	}
	if apierrors.IsNotFound(err) {
		return ErrPodNotFound
	}
	return err
}
