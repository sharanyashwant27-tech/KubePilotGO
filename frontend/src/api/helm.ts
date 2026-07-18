import { api } from './client'

export type HelmRelease = { name: string; namespace: string; revision: number; status: string; chart: string; appVersion: string; updated: string }
export type HelmRepository = { name: string; url: string }
export type Chart = { name: string; version: string; description: string; appVersion: string; repository: string }
type ReleaseInput = { name: string; chart: string; version?: string; values?: string }

export async function fetchReleases(namespace?: string) {
  return (await api.get<{ items: HelmRelease[] }>('/helm/releases', { params: { namespace, allNamespaces: !namespace } })).data.items
}
export async function fetchRepos() { return (await api.get<{ items: HelmRepository[] }>('/helm/repos')).data.items }
export async function addRepo(repo: HelmRepository) { await api.post('/helm/repos', repo) }
export async function removeRepo(name: string) { await api.delete(`/helm/repos/${encodeURIComponent(name)}`) }
export async function searchCharts(query: string) { return (await api.get<{ items: Chart[] }>('/helm/charts', { params: { query } })).data.items }
export async function installRelease(namespace: string, input: ReleaseInput) { return (await api.post(`/helm/namespaces/${namespace}/releases`, input)).data }
export async function upgradeRelease(namespace: string, name: string, input: ReleaseInput) { return (await api.put(`/helm/namespaces/${namespace}/releases/${name}`, input)).data }
export async function rollbackRelease(namespace: string, name: string, revision: number) { await api.post(`/helm/namespaces/${namespace}/releases/${name}/rollback`, undefined, { params: { revision } }) }
export async function uninstallRelease(namespace: string, name: string) { await api.delete(`/helm/namespaces/${namespace}/releases/${name}`) }
export async function releaseHistory(namespace: string, name: string) { return (await api.get<{ items: HelmRelease[] }>(`/helm/namespaces/${namespace}/releases/${name}/history`)).data.items }
export async function releaseValues(namespace: string, name: string) { return (await api.get<{ values: Record<string, unknown> }>(`/helm/namespaces/${namespace}/releases/${name}/values`, { params: { all: true } })).data.values }
