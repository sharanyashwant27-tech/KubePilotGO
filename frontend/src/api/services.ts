import { api } from './client'

export type K8sService = {
  name: string
  namespace: string
  type: string
  clusterIP?: string
  ports?: string[] | unknown
  selector?: Record<string, string>
  endpoints?: { ready: number; notReady: number }
  createdAt?: string
}

export async function listServices(namespace?: string) {
  return (await api.get<{ items: K8sService[] }>('/services', { params: { namespace: namespace || undefined } })).data.items
}

export async function getService(namespace: string, name: string) {
  return (await api.get<K8sService>('/services/item', { params: { namespace, name } })).data
}

export async function createService(payload: {
  namespace: string
  name: string
  type: string
  selector: Record<string, string>
  ports: { name?: string; port: number; targetPort?: number; protocol?: string }[]
}) {
  return (await api.post<K8sService>('/services', payload)).data
}

export async function updateService(payload: {
  namespace: string
  name: string
  type: string
  selector: Record<string, string>
  ports: { name?: string; port: number; targetPort?: number; protocol?: string }[]
}) {
  return (await api.put<K8sService>('/services', payload)).data
}

export async function deleteService(namespace: string, name: string) {
  await api.delete('/services', { params: { namespace, name } })
}
