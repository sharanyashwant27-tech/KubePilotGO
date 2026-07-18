package services

import (
	"context"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type DashboardOverview struct {
	Title   string                 `json:"title"`
	Cluster map[string]interface{} `json:"cluster"`
	Health  map[string]int         `json:"health"`
	Nodes   map[string]interface{} `json:"nodes"`
	Workloads map[string]int       `json:"workloads"`
	RecentAlerts []map[string]interface{} `json:"recentAlerts"`
	RecentEvents []map[string]interface{} `json:"recentEvents"`
	RecentLogs   []map[string]interface{} `json:"recentLogs"`
	ResourceUsage map[string]interface{}  `json:"resourceUsage"`
}

func (s *ClusterService) DashboardOverview(ctx context.Context) (*DashboardOverview, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}

	version, err := client.Clientset.Discovery().ServerVersion()
	if err != nil {
		return nil, err
	}

	nodes, err := client.Clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	namespaces, err := client.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	pods, err := client.Clientset.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	deployments, err := client.Clientset.AppsV1().Deployments("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	replicaSets, err := client.Clientset.AppsV1().ReplicaSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	daemonSets, err := client.Clientset.AppsV1().DaemonSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	statefulSets, err := client.Clientset.AppsV1().StatefulSets("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	jobs, err := client.Clientset.BatchV1().Jobs("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	cronJobs, err := client.Clientset.BatchV1().CronJobs("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	events, err := client.Clientset.CoreV1().Events("").List(ctx, metav1.ListOptions{Limit: 200})
	if err != nil {
		return nil, err
	}

	readyNodes, notReadyNodes := 0, 0
	var cpuCap, memCap resource.Quantity
	for _, node := range nodes.Items {
		isReady := false
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
				isReady = true
				break
			}
		}
		if isReady {
			readyNodes++
		} else {
			notReadyNodes++
		}
		cpuCap.Add(*node.Status.Capacity.Cpu())
		memCap.Add(*node.Status.Capacity.Memory())
	}

	runningPods, pendingPods, failedPods, succeededPods := 0, 0, 0, 0
	var cpuReq, memReq resource.Quantity
	for _, pod := range pods.Items {
		switch pod.Status.Phase {
		case corev1.PodRunning:
			runningPods++
		case corev1.PodPending:
			pendingPods++
		case corev1.PodFailed:
			failedPods++
		case corev1.PodSucceeded:
			succeededPods++
		}
		for _, container := range pod.Spec.Containers {
			if q := container.Resources.Requests.Cpu(); q != nil {
				cpuReq.Add(*q)
			}
			if q := container.Resources.Requests.Memory(); q != nil {
				memReq.Add(*q)
			}
		}
	}

	healthy := readyNodes + runningPods
	warning := pendingPods + int(countWarningEvents(events.Items))
	critical := notReadyNodes + failedPods

	sortedEvents := append([]corev1.Event(nil), events.Items...)
	sort.Slice(sortedEvents, func(i, j int) bool {
		return eventTime(sortedEvents[i]).After(eventTime(sortedEvents[j]))
	})

	recentEvents := make([]map[string]interface{}, 0, 10)
	recentLogs := make([]map[string]interface{}, 0, 10)
	for _, event := range sortedEvents {
		item := map[string]interface{}{
			"type":      event.Type,
			"reason":    event.Reason,
			"message":   event.Message,
			"namespace": event.Namespace,
			"object":    event.InvolvedObject.Kind + "/" + event.InvolvedObject.Name,
			"time":      eventTime(event),
		}
		if len(recentEvents) < 10 {
			recentEvents = append(recentEvents, item)
		}
		if event.InvolvedObject.Kind == "Pod" && len(recentLogs) < 10 {
			recentLogs = append(recentLogs, item)
		}
		if len(recentEvents) >= 10 && len(recentLogs) >= 10 {
			break
		}
	}

	cpuCapCores := float64(cpuCap.MilliValue()) / 1000
	cpuReqCores := float64(cpuReq.MilliValue()) / 1000
	memCapBytes := float64(memCap.Value())
	memReqBytes := float64(memReq.Value())

	cpuPercent := 0.0
	if cpuCapCores > 0 {
		cpuPercent = (cpuReqCores / cpuCapCores) * 100
	}
	memPercent := 0.0
	if memCapBytes > 0 {
		memPercent = (memReqBytes / memCapBytes) * 100
	}

	return &DashboardOverview{
		Title: "Kubernetes Dashboard",
		Cluster: map[string]interface{}{
			"version":  version.GitVersion,
			"platform": version.Platform,
			"status":   clusterStatus(critical, warning),
		},
		Health: map[string]int{
			"healthy":  healthy,
			"warning":  warning,
			"critical": critical,
		},
		Nodes: map[string]interface{}{
			"total":                len(nodes.Items),
			"ready":                readyNodes,
			"cpu":                  round1(cpuPercent),
			"memory":               round1(memPercent),
			"pods":                 len(pods.Items),
			"namespaces":           len(namespaces.Items),
			"cpuCapacity":          round1(cpuCapCores),
			"cpuRequested":         round1(cpuReqCores),
			"memoryCapacityBytes":  memCapBytes,
			"memoryRequestedBytes": memReqBytes,
		},
		Workloads: map[string]int{
			"deployments":  len(deployments.Items),
			"replicaSets":  len(replicaSets.Items),
			"daemonSets":   len(daemonSets.Items),
			"statefulSets": len(statefulSets.Items),
			"jobs":         len(jobs.Items),
			"cronJobs":     len(cronJobs.Items),
		},
		RecentAlerts: []map[string]interface{}{},
		RecentEvents: recentEvents,
		RecentLogs:   recentLogs,
		ResourceUsage: map[string]interface{}{
			"cpuPercent":    round1(cpuPercent),
			"memoryPercent": round1(memPercent),
			"podsRunning":   runningPods,
			"podsPending":   pendingPods,
			"podsFailed":    failedPods,
			"podsSucceeded": succeededPods,
		},
	}, nil
}

func clusterStatus(critical, warning int) string {
	if critical > 0 {
		return "critical"
	}
	if warning > 0 {
		return "warning"
	}
	return "healthy"
}

func countWarningEvents(events []corev1.Event) int64 {
	var n int64
	cutoff := time.Now().Add(-1 * time.Hour)
	for _, event := range events {
		if event.Type == corev1.EventTypeWarning && eventTime(event).After(cutoff) {
			n++
		}
	}
	return n
}

func eventTime(event corev1.Event) time.Time {
	if !event.LastTimestamp.IsZero() {
		return event.LastTimestamp.Time
	}
	if !event.EventTime.IsZero() {
		return event.EventTime.Time
	}
	return event.CreationTimestamp.Time
}

func round1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
