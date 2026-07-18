import type {
  ClusterNode,
  ClusterNodeDetail,
  DrainNodeOptions,
  NodeActionResult,
  RebootNodePayload,
} from '../types/nodes'
import { api } from './client'

export async function listNodes() {
  return (await api.get<{ items: ClusterNode[] }>('/nodes')).data.items
}

export async function getNode(name: string) {
  return (await api.get<ClusterNodeDetail>(`/nodes/${encodeURIComponent(name)}`)).data
}

export async function cordonNode(name: string) {
  return (await api.post<NodeActionResult>(`/nodes/${encodeURIComponent(name)}/cordon`)).data
}

export async function uncordonNode(name: string) {
  return (await api.post<NodeActionResult>(`/nodes/${encodeURIComponent(name)}/uncordon`)).data
}

export async function drainNode(name: string, options: DrainNodeOptions) {
  return (await api.post<NodeActionResult>(`/nodes/${encodeURIComponent(name)}/drain`, options)).data
}

export async function rebootNode(name: string, payload: RebootNodePayload = { confirm: true }) {
  return (await api.post<NodeActionResult>(`/nodes/${encodeURIComponent(name)}/reboot`, payload)).data
}
