# KubePilotGO Helm chart

Skeleton chart under `kubepilotgo/` for production packaging.

## Notes

- `secrets.JWT_SECRET` and `secrets.ADMIN_PASSWORD` are required.
- Default CORS is host-scoped (no `*`).
- Container runs as non-root UID `10001` with a read-only root filesystem.
- RBAC grants a focused ClusterRole — tighten further for your environment.
- Prefer TLS ingress termination in front of the Service.
- For cluster metrics, install `kube-prometheus-stack` separately and point `PROMETHEUS_URL` / `ALERTMANAGER_URL` / `GRAFANA_URL` at in-cluster services.

## Example

```bash
helm upgrade --install kubepilotgo ./kubepilotgo \
  --namespace kubepilotgo --create-namespace \
  --set secrets.JWT_SECRET="$(openssl rand -hex 32)" \
  --set secrets.ADMIN_PASSWORD='change-me' \
  --set env.DATABASE_URL='postgres://...' \
  --set env.CORS_ALLOW_ORIGINS='https://kubepilotgo.example.com'
```
