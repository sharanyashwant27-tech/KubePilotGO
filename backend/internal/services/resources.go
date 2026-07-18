package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	syaml "sigs.k8s.io/yaml"
)

type ResourceService struct {
	client *kubernetes.Clients
	Scope  *ClusterScope
}

func NewResourceService(client *kubernetes.Clients, scope *ClusterScope) *ResourceService {
	return &ResourceService{client: client, Scope: scope}
}

var kindGVR = map[string]schema.GroupVersionResource{
	"pods":                   {Group: "", Version: "v1", Resource: "pods"},
	"deployments":            {Group: "apps", Version: "v1", Resource: "deployments"},
	"statefulsets":           {Group: "apps", Version: "v1", Resource: "statefulsets"},
	"daemonsets":             {Group: "apps", Version: "v1", Resource: "daemonsets"},
	"jobs":                   {Group: "batch", Version: "v1", Resource: "jobs"},
	"cronjobs":               {Group: "batch", Version: "v1", Resource: "cronjobs"},
	"configmaps":             {Group: "", Version: "v1", Resource: "configmaps"},
	"secrets":                {Group: "", Version: "v1", Resource: "secrets"},
	"services":               {Group: "", Version: "v1", Resource: "services"},
	"ingresses":              {Group: "networking.k8s.io", Version: "v1", Resource: "ingresses"},
	"persistentvolumeclaims": {Group: "", Version: "v1", Resource: "persistentvolumeclaims"},
	"persistentvolumes":      {Group: "", Version: "v1", Resource: "persistentvolumes"},
	"storageclasses":         {Group: "storage.k8s.io", Version: "v1", Resource: "storageclasses"},
	"namespaces":             {Group: "", Version: "v1", Resource: "namespaces"},
	"networkpolicies":        {Group: "networking.k8s.io", Version: "v1", Resource: "networkpolicies"},
}

var clusterScoped = map[string]bool{
	"persistentvolumes": true,
	"storageclasses":    true,
	"namespaces":        true,
}

func (s *ResourceService) clients(ctx context.Context) (*kubernetes.Clients, error) {
	if s.Scope != nil {
		return s.Scope.Resolve(ctx)
	}
	if s.client == nil {
		return nil, ErrKubernetesUnavailable
	}
	return s.client, nil
}

func (s *ResourceService) resolve(kind string) (schema.GroupVersionResource, bool, error) {
	key := strings.ToLower(strings.TrimSpace(kind))
	gvr, ok := kindGVR[key]
	if !ok {
		return schema.GroupVersionResource{}, false, fmt.Errorf("unsupported kind %q", kind)
	}
	return gvr, clusterScoped[key], nil
}

func (s *ResourceService) dyn(ctx context.Context) (dynamic.Interface, error) {
	client, err := s.clients(ctx)
	if err != nil {
		return nil, err
	}
	return dynamic.NewForConfig(client.Rest)
}

func (s *ResourceService) List(ctx context.Context, kind, namespace, labelSelector string, limit int64) (map[string]interface{}, error) {
	gvr, cluster, err := s.resolve(kind)
	if err != nil {
		return nil, err
	}
	dyn, err := s.dyn(ctx)
	if err != nil {
		return nil, err
	}
	opts := metav1.ListOptions{LabelSelector: labelSelector}
	if limit > 0 {
		opts.Limit = limit
	}
	var list *unstructured.UnstructuredList
	if cluster {
		list, err = dyn.Resource(gvr).List(ctx, opts)
	} else {
		list, err = dyn.Resource(gvr).Namespace(namespace).List(ctx, opts)
	}
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(list.Items))
	for _, obj := range list.Items {
		items = append(items, summarizeResource(strings.ToLower(kind), obj))
	}
	return map[string]interface{}{"items": items, "kind": kind}, nil
}

func (s *ResourceService) Get(ctx context.Context, kind, namespace, name string) (map[string]interface{}, error) {
	obj, err := s.getObject(ctx, kind, namespace, name)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(kind, "secrets") {
		unstructured.RemoveNestedField(obj.Object, "data")
		unstructured.RemoveNestedField(obj.Object, "stringData")
	}
	return obj.Object, nil
}

func (s *ResourceService) YAML(ctx context.Context, kind, namespace, name string) (map[string]interface{}, error) {
	obj, err := s.getObject(ctx, kind, namespace, name)
	if err != nil {
		return nil, err
	}
	obj.SetManagedFields(nil)
	if strings.EqualFold(kind, "secrets") {
		unstructured.RemoveNestedField(obj.Object, "data")
		unstructured.RemoveNestedField(obj.Object, "stringData")
	}
	b, err := syaml.Marshal(obj.Object)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"yaml": string(b)}, nil
}

func (s *ResourceService) getObject(ctx context.Context, kind, namespace, name string) (*unstructured.Unstructured, error) {
	gvr, cluster, err := s.resolve(kind)
	if err != nil {
		return nil, err
	}
	dyn, err := s.dyn(ctx)
	if err != nil {
		return nil, err
	}
	if cluster {
		return dyn.Resource(gvr).Get(ctx, name, metav1.GetOptions{})
	}
	if namespace == "" {
		return nil, fmt.Errorf("namespace required")
	}
	return dyn.Resource(gvr).Namespace(namespace).Get(ctx, name, metav1.GetOptions{})
}

func summarizeResource(kind string, obj unstructured.Unstructured) map[string]interface{} {
	item := map[string]interface{}{
		"name":      obj.GetName(),
		"namespace": obj.GetNamespace(),
		"kind":      kind,
		"labels":    obj.GetLabels(),
		"createdAt": obj.GetCreationTimestamp().Time,
	}
	switch kind {
	case "secrets":
		if t, ok, _ := unstructured.NestedString(obj.Object, "type"); ok {
			item["type"] = t
		}
		if data, ok, _ := unstructured.NestedMap(obj.Object, "data"); ok {
			item["keys"] = len(data)
		}
	case "services":
		item["type"], _, _ = unstructured.NestedString(obj.Object, "spec", "type")
		item["clusterIP"], _, _ = unstructured.NestedString(obj.Object, "spec", "clusterIP")
	case "pods":
		item["phase"], _, _ = unstructured.NestedString(obj.Object, "status", "phase")
		item["node"], _, _ = unstructured.NestedString(obj.Object, "spec", "nodeName")
	case "deployments", "statefulsets", "daemonsets":
		item["ready"], _, _ = unstructured.NestedInt64(obj.Object, "status", "readyReplicas")
		item["replicas"], _, _ = unstructured.NestedInt64(obj.Object, "status", "replicas")
	case "persistentvolumeclaims":
		item["status"], _, _ = unstructured.NestedString(obj.Object, "status", "phase")
		item["storageClass"], _, _ = unstructured.NestedString(obj.Object, "spec", "storageClassName")
	case "persistentvolumes":
		item["status"], _, _ = unstructured.NestedString(obj.Object, "status", "phase")
	case "namespaces":
		item["status"], _, _ = unstructured.NestedString(obj.Object, "status", "phase")
	case "ingresses":
		rules, _, _ := unstructured.NestedSlice(obj.Object, "spec", "rules")
		item["rules"] = len(rules)
	}
	return item
}
