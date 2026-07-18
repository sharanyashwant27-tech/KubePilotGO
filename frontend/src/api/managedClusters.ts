import type { ManagedCluster, ManagedClusterDetail } from '../types/clusters'
import type { Namespace } from '../types'
import { api } from './client'

export async function listManagedClusters() {
  return (await api.get<{ items: ManagedCluster[] }>('/clusters')).data.items
}

export async function addManagedCluster(payload: { name: string; kubeconfig: string; context?: string }) {
  return (await api.post<ManagedClusterDetail>('/clusters', payload)).data
}

export async function importManagedClusters(payload: { kubeconfig: string; namePrefix?: string }) {
  return (await api.post<{ items: ManagedClusterDetail[] }>('/clusters/import', payload)).data.items
}

export async function removeManagedCluster(id: number) {
  return api.delete(`/clusters/${id}`)
}

export async function getManagedCluster(id: number) {
  return (await api.get<ManagedClusterDetail>(`/clusters/${id}`)).data
}

export async function getManagedClusterNamespaces(id: number) {
  return (await api.get<{ items: Namespace[] }>(`/clusters/${id}/namespaces`)).data.items
}
