package services

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/yashs/kubepilotgo/internal/kubernetes"
	"github.com/yashs/kubepilotgo/internal/repository"
)

type clusterIDKey struct{}

func WithClusterID(ctx context.Context, id uint) context.Context {
	if id == 0 {
		return ctx
	}
	return context.WithValue(ctx, clusterIDKey{}, id)
}

func ClusterIDFromContext(ctx context.Context) uint {
	if ctx == nil {
		return 0
	}
	id, _ := ctx.Value(clusterIDKey{}).(uint)
	return id
}

func ParseClusterID(raw string) uint {
	if raw == "" {
		return 0
	}
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0
	}
	return uint(n)
}

type cachedClient struct {
	clients   *kubernetes.Clients
	expiresAt time.Time
}

// ClusterScope resolves a Kubernetes client for the default runtime cluster
// or a managed cluster stored in the database.
type ClusterScope struct {
	Default *kubernetes.Clients
	Repo    *repository.ClusterRepository

	mu    sync.Mutex
	cache map[uint]cachedClient
}

func NewClusterScope(defaultClient *kubernetes.Clients, repo *repository.ClusterRepository) *ClusterScope {
	return &ClusterScope{
		Default: defaultClient,
		Repo:    repo,
		cache:   map[uint]cachedClient{},
	}
}

func (s *ClusterScope) Resolve(ctx context.Context) (*kubernetes.Clients, error) {
	if s == nil {
		return nil, ErrKubernetesUnavailable
	}
	id := ClusterIDFromContext(ctx)
	if id == 0 {
		if s.Default == nil {
			return nil, ErrKubernetesUnavailable
		}
		return s.Default, nil
	}
	return s.ResolveID(id)
}

func (s *ClusterScope) ResolveID(id uint) (*kubernetes.Clients, error) {
	if s == nil {
		return nil, ErrKubernetesUnavailable
	}
	if id == 0 {
		if s.Default == nil {
			return nil, ErrKubernetesUnavailable
		}
		return s.Default, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cached, ok := s.cache[id]; ok && time.Now().Before(cached.expiresAt) {
		return cached.clients, nil
	}
	if s.Repo == nil {
		return nil, ErrClusterNotFound
	}
	cluster, err := s.Repo.Get(id)
	if err != nil {
		return nil, ErrClusterNotFound
	}
	clients, _, _, err := kubernetes.NewFromKubeconfig([]byte(cluster.KubeConfig), cluster.Context)
	if err != nil {
		return nil, fmt.Errorf("cluster %d kubeconfig: %w", id, err)
	}
	s.cache[id] = cachedClient{clients: clients, expiresAt: time.Now().Add(5 * time.Minute)}
	return clients, nil
}

func (s *ClusterScope) Invalidate(id uint) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cache, id)
}
