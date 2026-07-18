# Deployments

Kubernetes manifests and Helm charts belong in this directory.

- `kubernetes/` — raw manifests and Kustomize overlays
- `helm/kubepilotgo/` — production Helm chart skeleton (non-root, secret-required JWT, scoped RBAC)
- `kubeconfig.placeholder` — allows the local Compose stack to start without a cluster
- `kubeconfig.kind` — generated internal kubeconfig for a local kind cluster (see root README → "Local Kubernetes with kind"); machine-specific and not committed

See also root `docker-compose.prod.yml` for a PostgreSQL Compose profile and hardened CORS/JWT defaults.

## Cluster metrics

For production cluster metrics, install the Prometheus community
`kube-prometheus-stack` chart. Keep its `node-exporter`, `kube-state-metrics`,
and kubelet/cAdvisor scraping enabled; KubePilotGO's curated dashboards use
metrics supplied by those exporters. The local Compose configuration does not
run node-exporter because its host mounts are not portable across Windows Docker
installations.
