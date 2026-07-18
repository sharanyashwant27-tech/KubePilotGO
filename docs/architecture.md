# Architecture

NGINX serves the React SPA on port `8097` and proxies `/api` and `/ws` to the
Go service. The backend integrates with Kubernetes, Helm, Prometheus,
AlertManager, Redis, and SQLite or PostgreSQL.

Runtime configuration lives in `.env`; infrastructure-specific configuration
is grouped under `docker/`, `monitoring/`, `alerts/`, and `deployments/`.
