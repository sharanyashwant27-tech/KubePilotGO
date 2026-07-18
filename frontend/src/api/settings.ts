import type { HelmRelease } from '../types'
import { api } from './client'

export async function fetchHealth() {
  return (await api.get('/health')).data
}

export async function fetchReady() {
  return (await api.get('/ready')).data
}

export async function fetchHelmReleases() {
  return (await api.get<{ items: HelmRelease[] }>('/helm/releases')).data.items
}

export async function uninstallHelmRelease(namespace: string, name: string) {
  return api.delete(`/helm/namespaces/${namespace}/releases/${name}`)
}

export async function rollbackHelmRelease(namespace: string, name: string) {
  return api.post(`/helm/namespaces/${namespace}/releases/${name}/rollback`)
}

export async function fetchResourceYAML(namespace: string, kind: 'deployments' | 'configmaps', name: string) {
  return (await api.get<{ yaml: string }>(`/namespaces/${namespace}/${kind}/${name}/yaml`)).data.yaml
}

export async function applyYAML(yaml: string, dryRun: boolean) {
  return (await api.post('/yaml/apply', { yaml, dryRun })).data
}
