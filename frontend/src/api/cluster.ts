import type { ClusterInfo, Deployment, Namespace, Node, Pod, Service } from '../types'
import { api } from './client'

export async function fetchClusterInfo() {
  return (await api.get<ClusterInfo>('/cluster/info')).data
}

export async function fetchNamespaces() {
  return (await api.get<{ items: Namespace[] }>('/namespaces')).data.items
}

export async function fetchNodes() {
  return (await api.get<{ items: Node[] }>('/nodes')).data.items
}

export async function fetchPods(namespace: string) {
  return (await api.get<{ items: Pod[] }>(`/namespaces/${namespace}/pods`)).data.items
}

export async function fetchDeployments(namespace: string) {
  return (await api.get<{ items: Deployment[] }>(`/namespaces/${namespace}/deployments`)).data.items
}

export async function fetchServices(namespace: string) {
  return (await api.get<{ items: Service[] }>(`/namespaces/${namespace}/services`)).data.items
}
