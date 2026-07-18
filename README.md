# KubePilotGO

Kubernetes operations console: Go/Gin API, React UI, NGINX on **localhost:8097**.

## Project structure

```text
KubePilotGO/
├── backend/       Go API and integrations
├── frontend/      React web application
├── deployments/   Kubernetes and Helm deployment assets
├── docs/          Architecture and project documentation
├── docker/        Container and NGINX configuration
├── scripts/       Local lifecycle scripts
├── monitoring/    Prometheus and Grafana configuration
├── alerts/        AlertManager configuration
└── README.md
```

## Stack

- **Backend:** Go, Gin, client-go, Helm SDK, Gorilla WebSocket, Prometheus/AlertManager clients, Zap, JWT, SQLite/PostgreSQL, Redis
- **Frontend:** React, TypeScript, Vite, Material UI, React Query, Recharts, xterm.js, Monaco Editor
- **Infra:** Docker Compose, NGINX, Prometheus, Grafana, AlertManager, Redis

## Quick start (Docker Compose)

1. Ensure Docker is running.
2. Copy env defaults:

```bash
cp .env.example .env
```

3. For cluster features, point the API at a reachable kubeconfig (Compose defaults to a placeholder so the stack still boots without a cluster). Two options:
   - **Existing cluster:** set `KUBECONFIG_HOST_PATH` in `.env` to a kubeconfig whose API server is reachable from inside the container network.
   - **Local kind cluster:** follow [Local Kubernetes with kind](#local-kubernetes-with-kind) below.
4. Start the stack:

```bash
docker compose up --build
```

5. Open [http://localhost:8097](http://localhost:8097)

- Default login: `admin` / `admin123`
- Grafana: [http://localhost:3000](http://localhost:3000) (`admin` / `admin`)
- Prometheus: [http://localhost:9090](http://localhost:9090)
- AlertManager: [http://localhost:9093](http://localhost:9093)

Redis runs inside Compose only (not published to the host).

## Local Kubernetes with kind

The Compose API container needs a cluster whose API server is reachable over
the Docker network. The easiest local option is [kind](https://kind.sigs.k8s.io/):

```bash
# 1. Install kind (Go toolchain) and create a cluster
go install sigs.k8s.io/kind@latest
kind create cluster --name kubepilot

# 2. Export an internal kubeconfig that references the control-plane by its
#    Docker DNS name (kubepilot-control-plane:6443), valid inside containers
kind get kubeconfig --internal --name kubepilot > deployments/kubeconfig.kind

# 3. Recreate the API so it joins the kind network and mounts the kubeconfig
docker compose up -d --force-recreate api
```

`docker-compose.override.yml` (auto-merged by `docker compose up`) attaches the
`api` service to the external `kind` network and mounts `deployments/kubeconfig.kind`.
Deleting the cluster (`kind delete cluster --name kubepilot`) removes the `kind`
network — recreate the cluster or remove the override before starting Compose again.

## Local development

### Backend

```bash
cd backend
go run ./cmd/server
```

API listens on `:8080`. Set `DATABASE_URL=sqlite://data/kubepilot.db` and optionally `KUBECONFIG`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Vite proxies `/api` and `/ws` to `localhost:8080`.

## Features

| Area | Capabilities |
|------|----------------|
| Foundation | JWT access/refresh tokens, API keys, RBAC roles/permissions/groups, OIDC login, `/api` + `/api/v1` dual mount |
| Cluster management | Add / import / remove managed clusters, health, Kubernetes version, API server status, certificate expiry, namespace browser |
| Multi-cluster | Per-request cluster scoping via `X-Cluster-ID`; switch clusters from the app bar |
| Workloads | Nodes (cordon/drain/reboot), pods, deployments (scale/restart/rollout), services, ingress, ConfigMaps, secrets, storage |
| Resource explorer | Generic GVR browser with JSON/YAML detail views |
| Helm & YAML | Helm repos/charts/releases, YAML validate/diff/apply, multi-session terminal |
| Observability | Curated metrics, advanced logs, monitoring stack status (Prometheus/AlertManager/Grafana) |
| Alerting | Alert history, acknowledgements, notification channels (Slack/email/webhook) |
| Navigation | Dashboard, Cluster, and Nodes summary cards link to their respective pages |

## Notes

- **Cluster access** requires a kubeconfig reachable from the API container — either a remote cluster via `KUBECONFIG_HOST_PATH` or a local kind cluster (see [Local Kubernetes with kind](#local-kubernetes-with-kind)).
- Rich CPU/memory charts need metrics in Prometheus (e.g. cadvisor / kube-state-metrics). The Compose Prometheus instance scrapes itself and can be extended.
- PostgreSQL: set `DATABASE_URL=postgres://user:pass@host:5432/kubepilotgo`.
- Production packaging: see `docker-compose.prod.yml` and the Helm chart under `deployments/helm/kubepilotgo/`.
