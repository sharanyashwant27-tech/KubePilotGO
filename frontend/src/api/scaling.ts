import { api } from './client'

export type HPA = {
  name: string
  namespace: string
  targetName: string
  targetKind: string
  minReplicas?: number
  maxReplicas: number
  currentReplicas: number
  desiredReplicas: number
  metrics?: unknown[]
}
export type HPAInput = {
  namespace: string
  name: string
  targetName: string
  minReplicas?: number
  maxReplicas: number
  metrics?: unknown[]
}
export async function listHPA(namespace?: string) {
  return (await api.get<{ items: HPA[] }>('/hpa', { params: { namespace } })).data.items ?? []
}
export async function createHPA(input: HPAInput) {
  return (await api.post<HPA>('/hpa', input)).data
}
export async function updateHPA(input: HPAInput) {
  return (await api.put<HPA>('/hpa', input)).data
}
export async function deleteHPA(namespace: string, name: string) {
  await api.delete('/hpa', { params: { namespace, name } })
}
export async function listVPA(namespace?: string) {
  return (await api.get<{ items: Record<string, unknown>[] }>('/vpa', { params: { namespace } })).data.items ?? []
}
export type ClusterAutoscalerStatus = {
  available: boolean
  source?: string
  name?: string
  readyReplicas?: number
  desiredReplicas?: number
  status?: Record<string, string>
}
export async function getClusterAutoscalerStatus() {
  return (await api.get<ClusterAutoscalerStatus>('/cluster-autoscaler')).data
}
