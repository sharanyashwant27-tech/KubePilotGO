package services

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/kubectl/pkg/drain"
)

var (
	ErrNodeNotFound     = errors.New("node not found")
	ErrRebootConfirm    = errors.New("reboot requires confirm:true")
	ErrInvalidDrainOpts = errors.New("invalid drain options")
)

type NodeService struct {
	client *kubernetes.Clients
	Scope  *ClusterScope
}

func NewNodeService(client *kubernetes.Clients, scope *ClusterScope) *NodeService {
	return &NodeService{client: client, Scope: scope}
}

func (s *NodeService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

type DrainOptions struct {
	Force              bool `json:"force"`
	DeleteEmptyDirData bool `json:"deleteEmptyDirData"`
	GracePeriodSeconds *int `json:"gracePeriodSeconds"`
}

type RebootOptions struct {
	Confirm bool `json:"confirm"`
}

type nodeMetricsUsage struct {
	CPU    resource.Quantity
	Memory resource.Quantity
}

func (s *NodeService) ListNodes(ctx context.Context) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	list, err := client.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	metrics := s.fetchNodeMetrics(ctx)
	items := make([]map[string]interface{}, 0, len(list.Items))
	for i := range list.Items {
		usage, hasMetrics := metrics[list.Items[i].Name]
		items = append(items, s.toNodeView(&list.Items[i], usage, hasMetrics))
	}
	return map[string]interface{}{"items": items}, nil
}

func (s *NodeService) GetNode(ctx context.Context, name string) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	node, err := client.Clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	metrics := s.fetchNodeMetrics(ctx)
	usage, hasMetrics := metrics[node.Name]
	return s.toNodeView(node, usage, hasMetrics), nil
}

func (s *NodeService) Cordon(ctx context.Context, name string) (map[string]interface{}, error) {
	return s.setUnschedulable(ctx, name, true)
}

func (s *NodeService) Uncordon(ctx context.Context, name string) (map[string]interface{}, error) {
	return s.setUnschedulable(ctx, name, false)
}

func (s *NodeService) setUnschedulable(ctx context.Context, name string, unschedulable bool) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	node, err := client.Clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}
	helper := &drain.Helper{
		Ctx:    ctx,
		Client: client.Clientset,
		Out:    io.Discard,
		ErrOut: io.Discard,
	}
	if err := drain.RunCordonOrUncordon(helper, node, unschedulable); err != nil {
		return nil, err
	}
	action := "uncordoned"
	if unschedulable {
		action = "cordoned"
	}
	return map[string]interface{}{
		"name":          name,
		"status":        action,
		"message":       fmt.Sprintf("node %s %s", name, action),
		"unschedulable": unschedulable,
	}, nil
}

func (s *NodeService) Drain(ctx context.Context, name string, opts DrainOptions) (map[string]interface{}, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	node, err := client.Clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}

	grace := -1
	if opts.GracePeriodSeconds != nil {
		if *opts.GracePeriodSeconds < 0 {
			return nil, fmt.Errorf("%w: gracePeriodSeconds must be >= 0", ErrInvalidDrainOpts)
		}
		grace = *opts.GracePeriodSeconds
	}

	var outBuf, errBuf bytes.Buffer
	helper := &drain.Helper{
		Ctx:                 ctx,
		Client:              client.Clientset,
		Force:               opts.Force,
		GracePeriodSeconds:  grace,
		IgnoreAllDaemonSets: true,
		DeleteEmptyDirData:  opts.DeleteEmptyDirData,
		Timeout:             5 * time.Minute,
		Out:                 &outBuf,
		ErrOut:              &errBuf,
	}

	if err := drain.RunCordonOrUncordon(helper, node, true); err != nil {
		return nil, fmt.Errorf("cordon before drain: %w", err)
	}

	list, filterErrs := helper.GetPodsForDeletion(name)
	if len(filterErrs) > 0 {
		msgs := make([]string, 0, len(filterErrs))
		for _, e := range filterErrs {
			msgs = append(msgs, e.Error())
		}
		return nil, fmt.Errorf("drain pod selection failed: %s", strings.Join(msgs, "; "))
	}

	podNames := make([]string, 0, len(list.Pods()))
	for _, pod := range list.Pods() {
		podNames = append(podNames, fmt.Sprintf("%s/%s", pod.Namespace, pod.Name))
	}

	if err := helper.DeleteOrEvictPods(list.Pods()); err != nil {
		return nil, fmt.Errorf("drain failed: %w", err)
	}

	result := map[string]interface{}{
		"name":               name,
		"status":             "drained",
		"message":            fmt.Sprintf("node %s drained (%d pods evicted/deleted)", name, len(podNames)),
		"unschedulable":      true,
		"force":              opts.Force,
		"deleteEmptyDirData": opts.DeleteEmptyDirData,
		"gracePeriodSeconds": grace,
		"pods":               podNames,
		"ignoredDaemonSets":  true,
		"warnings":           strings.TrimSpace(errBuf.String()),
		"output":             strings.TrimSpace(outBuf.String()),
	}
	if warnings := list.Warnings(); warnings != "" {
		result["selectionWarnings"] = warnings
	}
	return result, nil
}

func (s *NodeService) Reboot(ctx context.Context, name string, opts RebootOptions) (map[string]interface{}, error) {
	if !opts.Confirm {
		return nil, ErrRebootConfirm
	}
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := client.Clientset.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{}); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNodeNotFound
		}
		return nil, err
	}

	podName := rebootPodName(name)
	ns := "kube-system"
	_ = client.Clientset.CoreV1().Pods(ns).Delete(ctx, podName, metav1.DeleteOptions{})

	privileged := true
	hostPathType := corev1.HostPathDirectory
	var activeDeadline int64 = 120
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: ns,
			Labels: map[string]string{
				"app.kubernetes.io/name":      "kubepilotgo",
				"app.kubernetes.io/component": "node-reboot",
				"kubepilotgo/node":            truncateLabel(name),
			},
			Annotations: map[string]string{
				"kubepilotgo/purpose": "node-reboot",
				"kubepilotgo/node":    name,
			},
		},
		Spec: corev1.PodSpec{
			NodeName:              name,
			HostPID:               true,
			RestartPolicy:         corev1.RestartPolicyNever,
			ActiveDeadlineSeconds: &activeDeadline,
			Tolerations: []corev1.Toleration{
				{Operator: corev1.TolerationOpExists},
			},
			Containers: []corev1.Container{
				{
					Name:            "reboot",
					Image:           "busybox:1.36",
					ImagePullPolicy: corev1.PullIfNotPresent,
					Command:         []string{"chroot", "/host", "sh", "-c", "systemctl reboot || reboot"},
					SecurityContext: &corev1.SecurityContext{Privileged: &privileged},
					VolumeMounts: []corev1.VolumeMount{
						{Name: "host-root", MountPath: "/host"},
					},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name: "host-root",
					VolumeSource: corev1.VolumeSource{
						HostPath: &corev1.HostPathVolumeSource{
							Path: "/",
							Type: &hostPathType,
						},
					},
				},
			},
		},
	}

	created, err := client.Clientset.CoreV1().Pods(ns).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("create reboot pod: %w", err)
	}

	return map[string]interface{}{
		"name":      name,
		"status":    "accepted",
		"message":   fmt.Sprintf("reboot initiated for node %s via privileged pod", name),
		"pod":       created.Name,
		"namespace": created.Namespace,
		"phase":     string(created.Status.Phase),
		"policy": map[string]interface{}{
			"activeDeadlineSeconds": activeDeadline,
			"restartPolicy":         string(corev1.RestartPolicyNever),
			"cleanup":               "pod is replaced on next reboot request; ActiveDeadlineSeconds bounds lifetime",
		},
	}, nil
}

func (s *NodeService) fetchNodeMetrics(ctx context.Context) map[string]nodeMetricsUsage {
	out := map[string]nodeMetricsUsage{}
	client, err := s.clients(ctx)
	if err != nil {
		return out
	}
	raw, err := client.Clientset.CoreV1().RESTClient().Get().
		AbsPath("/apis/metrics.k8s.io/v1beta1/nodes").
		Do(ctx).Raw()
	if err != nil {
		return out
	}

	var payload struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Usage map[string]string `json:"usage"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return out
	}
	for _, item := range payload.Items {
		usage := nodeMetricsUsage{}
		if cpuRaw, ok := item.Usage["cpu"]; ok {
			if q, err := resource.ParseQuantity(cpuRaw); err == nil {
				usage.CPU = q
			}
		}
		if memRaw, ok := item.Usage["memory"]; ok {
			if q, err := resource.ParseQuantity(memRaw); err == nil {
				usage.Memory = q
			}
		}
		out[item.Metadata.Name] = usage
	}
	return out
}

func (s *NodeService) toNodeView(node *corev1.Node, usage nodeMetricsUsage, hasMetrics bool) map[string]interface{} {
	ready := "Unknown"
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			ready = string(condition.Status)
			break
		}
	}

	status := "Unknown"
	switch ready {
	case string(corev1.ConditionTrue):
		status = "Ready"
	case string(corev1.ConditionFalse):
		status = "NotReady"
	}
	if node.Spec.Unschedulable {
		status += ",SchedulingDisabled"
	}

	cpuCap := quantityString(node.Status.Capacity, corev1.ResourceCPU)
	cpuAlloc := quantityString(node.Status.Allocatable, corev1.ResourceCPU)
	memCap := quantityString(node.Status.Capacity, corev1.ResourceMemory)
	memAlloc := quantityString(node.Status.Allocatable, corev1.ResourceMemory)
	diskCap := quantityString(node.Status.Capacity, corev1.ResourceEphemeralStorage)
	diskAlloc := quantityString(node.Status.Allocatable, corev1.ResourceEphemeralStorage)

	cpuPercent := usagePercent(usage.CPU, node.Status.Capacity.Cpu(), hasMetrics)
	memPercent := usagePercent(usage.Memory, node.Status.Capacity.Memory(), hasMetrics)

	var cpuCores, memBytes *float64
	if hasMetrics {
		vCPU := usage.CPU.AsApproximateFloat64()
		cpuCores = &vCPU
		vMem := float64(usage.Memory.Value())
		memBytes = &vMem
	}

	labels := node.Labels
	if labels == nil {
		labels = map[string]string{}
	}

	taints := make([]map[string]interface{}, 0, len(node.Spec.Taints))
	for _, t := range node.Spec.Taints {
		item := map[string]interface{}{
			"key":    t.Key,
			"effect": string(t.Effect),
		}
		if t.Value != "" {
			item["value"] = t.Value
		}
		if t.TimeAdded != nil {
			item["timeAdded"] = t.TimeAdded.Time
		}
		taints = append(taints, item)
	}

	conditions := make([]map[string]interface{}, 0, len(node.Status.Conditions))
	for _, c := range node.Status.Conditions {
		conditions = append(conditions, map[string]interface{}{
			"type":               string(c.Type),
			"status":             string(c.Status),
			"reason":             c.Reason,
			"message":            c.Message,
			"lastHeartbeatTime":  c.LastHeartbeatTime.Time,
			"lastTransitionTime": c.LastTransitionTime.Time,
		})
	}

	capacity := resourceMap(node.Status.Capacity)
	allocatable := resourceMap(node.Status.Allocatable)

	usageView := map[string]interface{}{
		"cpuPercent":    cpuPercent,
		"memoryPercent": memPercent,
		"diskPercent":   nil,
		"cpuCores":      cpuCores,
		"memoryBytes":   memBytes,
		"diskBytes":     nil,
	}

	return map[string]interface{}{
		"name":              node.Name,
		"ready":             ready,
		"status":            status,
		"version":           node.Status.NodeInfo.KubeletVersion,
		"osImage":           node.Status.NodeInfo.OSImage,
		"containerRuntime":  node.Status.NodeInfo.ContainerRuntimeVersion,
		"architecture":      node.Status.NodeInfo.Architecture,
		"kernelVersion":     node.Status.NodeInfo.KernelVersion,
		"age":               node.CreationTimestamp.Time,
		"createdAt":         node.CreationTimestamp.Time,
		"unschedulable":     node.Spec.Unschedulable,
		"roles":             nodeRoles(labels),
		"labels":            labels,
		"taints":            taints,
		"conditions":        conditions,
		"capacity":          capacity,
		"allocatable":       allocatable,
		"usage":             usageView,
		"cpuCapacity":       cpuCap,
		"cpuAllocatable":    cpuAlloc,
		"cpuPercent":        cpuPercent,
		"memoryCapacity":    memCap,
		"memoryAllocatable": memAlloc,
		"memoryPercent":     memPercent,
		"diskCapacity":      diskCap,
		"diskAllocatable":   diskAlloc,
		"diskPercent":       nil,
	}
}

func quantityString(list corev1.ResourceList, name corev1.ResourceName) string {
	if q, ok := list[name]; ok {
		return q.String()
	}
	return "0"
}

func resourceMap(list corev1.ResourceList) map[string]string {
	out := map[string]string{}
	for name, q := range list {
		key := string(name)
		out[key] = q.String()
		switch name {
		case corev1.ResourceCPU:
			out["cpu"] = q.String()
		case corev1.ResourceMemory:
			out["memory"] = q.String()
		case corev1.ResourcePods:
			out["pods"] = q.String()
		case corev1.ResourceEphemeralStorage:
			out["ephemeralStorage"] = q.String()
			out["ephemeral-storage"] = q.String()
		}
	}
	return out
}

func usagePercent(used resource.Quantity, capacity *resource.Quantity, hasMetrics bool) interface{} {
	if !hasMetrics || capacity == nil || capacity.IsZero() {
		return nil
	}
	capVal := capacity.AsApproximateFloat64()
	if capVal <= 0 {
		return nil
	}
	pct := (used.AsApproximateFloat64() / capVal) * 100
	return round2(pct)
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}

func nodeRoles(labels map[string]string) []string {
	roles := make([]string, 0)
	for k := range labels {
		if strings.HasPrefix(k, "node-role.kubernetes.io/") {
			role := strings.TrimPrefix(k, "node-role.kubernetes.io/")
			if role == "" {
				role = "master"
			}
			roles = append(roles, role)
		}
	}
	if len(roles) == 0 {
		roles = append(roles, "worker")
	}
	return roles
}

func rebootPodName(nodeName string) string {
	sum := sha1.Sum([]byte(nodeName))
	short := hex.EncodeToString(sum[:])[:8]
	safe := sanitizeDNSLabel(nodeName)
	name := fmt.Sprintf("kubepilot-reboot-%s-%s", safe, short)
	if len(name) > 63 {
		name = name[:63]
		name = strings.Trim(name, "-")
	}
	return name
}

func sanitizeDNSLabel(v string) string {
	v = strings.ToLower(v)
	var b strings.Builder
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "node"
	}
	if len(out) > 30 {
		out = out[:30]
		out = strings.Trim(out, "-")
	}
	return out
}

func truncateLabel(v string) string {
	v = sanitizeDNSLabel(v)
	if len(v) > 63 {
		return v[:63]
	}
	return v
}
