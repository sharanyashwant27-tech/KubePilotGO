package services

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"reflect"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	k8syaml "k8s.io/apimachinery/pkg/util/yaml"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/restmapper"
	syaml "sigs.k8s.io/yaml"
)

type YAMLService struct {
	K8s   *kubernetes.Clients
	Scope *ClusterScope
}

type YAMLResult struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
}

func (s *YAMLService) mapper(ctx context.Context) (*dynamic.DynamicClient, meta.RESTMapper, error) {
	clients := s.K8s
	if s.Scope != nil {
		resolved, err := s.Scope.Resolve(ctx)
		if err != nil {
			return nil, nil, err
		}
		clients = resolved
	}
	if clients == nil {
		return nil, nil, fmt.Errorf("kubernetes client unavailable")
	}
	dyn, err := dynamic.NewForConfig(clients.Rest)
	if err != nil {
		return nil, nil, err
	}
	gr, err := restmapper.GetAPIGroupResources(clients.Clientset.Discovery())
	if err != nil {
		return nil, nil, err
	}
	return dyn, restmapper.NewDiscoveryRESTMapper(gr), nil
}

func decodeDocuments(content string) ([]*unstructured.Unstructured, error) {
	decoder := unstructured.UnstructuredJSONScheme
	reader := k8syaml.NewYAMLReader(bufio.NewReader(bytes.NewReader([]byte(content))))
	objects := []*unstructured.Unstructured{}
	for {
		doc, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(bytes.TrimSpace(doc)) == 0 {
			continue
		}
		obj := &unstructured.Unstructured{}
		_, _, err = decoder.Decode(doc, nil, obj)
		if err != nil {
			return nil, err
		}
		if obj.GetKind() == "" || obj.GetName() == "" {
			return nil, fmt.Errorf("each YAML document requires apiVersion, kind, and metadata.name")
		}
		objects = append(objects, obj)
	}
	if len(objects) == 0 {
		return nil, fmt.Errorf("no Kubernetes resources found")
	}
	return objects, nil
}

func (s *YAMLService) resource(obj *unstructured.Unstructured, dyn *dynamic.DynamicClient, mapper meta.RESTMapper) (dynamic.ResourceInterface, error) {
	gvk := obj.GroupVersionKind()
	mapping, err := mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if err != nil {
		return nil, err
	}
	resource := dyn.Resource(mapping.Resource)
	if mapping.Scope.Name() == meta.RESTScopeNameNamespace {
		ns := obj.GetNamespace()
		if ns == "" {
			ns = "default"
			obj.SetNamespace(ns)
		}
		return resource.Namespace(ns), nil
	}
	return resource, nil
}

func result(obj *unstructured.Unstructured, status string) YAMLResult {
	return YAMLResult{Name: obj.GetName(), Namespace: obj.GetNamespace(), Kind: obj.GetKind(), Status: status}
}

func (s *YAMLService) Validate(ctx context.Context, content string, force bool) ([]YAMLResult, error) {
	return s.apply(ctx, content, true, force)
}

func (s *YAMLService) Apply(ctx context.Context, content string, dryRun, force bool) ([]YAMLResult, error) {
	return s.apply(ctx, content, dryRun, force)
}

func (s *YAMLService) apply(ctx context.Context, content string, dryRun, force bool) ([]YAMLResult, error) {
	objects, err := decodeDocuments(content)
	if err != nil {
		return nil, err
	}
	dyn, mapper, err := s.mapper(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]YAMLResult, 0, len(objects))
	for _, obj := range objects {
		resource, err := s.resource(obj, dyn, mapper)
		if err != nil {
			return nil, err
		}
		data, err := obj.MarshalJSON()
		if err != nil {
			return nil, err
		}
		options := metav1.PatchOptions{FieldManager: "kubepilotgo", Force: &force}
		if dryRun {
			options.DryRun = []string{metav1.DryRunAll}
		}
		applied, err := resource.Patch(ctx, obj.GetName(), types.ApplyPatchType, data, options)
		if err != nil {
			createOptions := metav1.CreateOptions{FieldManager: "kubepilotgo"}
			if dryRun {
				createOptions.DryRun = []string{metav1.DryRunAll}
			}
			applied, err = resource.Create(ctx, obj, createOptions)
			if err != nil {
				return nil, err
			}
		}
		status := "applied"
		if dryRun {
			status = "validated"
		}
		results = append(results, result(applied, status))
	}
	return results, nil
}

func (s *YAMLService) Diff(ctx context.Context, content string) ([]map[string]interface{}, error) {
	objects, err := decodeDocuments(content)
	if err != nil {
		return nil, err
	}
	dyn, mapper, err := s.mapper(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]interface{}, 0, len(objects))
	for _, proposed := range objects {
		resource, err := s.resource(proposed, dyn, mapper)
		if err != nil {
			return nil, err
		}
		current, err := resource.Get(ctx, proposed.GetName(), metav1.GetOptions{})
		if err != nil {
			items = append(items, map[string]interface{}{"resource": result(proposed, "new"), "current": nil, "proposed": proposed.Object, "changed": true})
			continue
		}
		current.Object["metadata"] = metadataForDiff(current.Object["metadata"])
		proposed.Object["metadata"] = metadataForDiff(proposed.Object["metadata"])
		items = append(items, map[string]interface{}{"resource": result(proposed, "existing"), "current": current.Object, "proposed": proposed.Object, "changed": !reflect.DeepEqual(current.Object, proposed.Object)})
	}
	return items, nil
}

func metadataForDiff(value interface{}) interface{} {
	metadata, ok := value.(map[string]interface{})
	if !ok {
		return value
	}
	delete(metadata, "managedFields")
	delete(metadata, "resourceVersion")
	delete(metadata, "uid")
	delete(metadata, "creationTimestamp")
	delete(metadata, "generation")
	return metadata
}

func (s *YAMLService) Get(ctx context.Context, kind, namespace, name string) (string, error) {
	content := fmt.Sprintf("apiVersion: v1\nkind: %s\nmetadata:\n  name: %s\n  namespace: %s\n", kind, name, namespace)
	objects, err := decodeDocuments(content)
	if err != nil {
		return "", err
	}
	dyn, mapper, err := s.mapper(ctx)
	if err != nil {
		return "", err
	}
	resource, err := s.resource(objects[0], dyn, mapper)
	if err != nil {
		return "", err
	}
	object, err := resource.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	object.SetManagedFields(nil)
	data, err := syaml.Marshal(object.Object)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
