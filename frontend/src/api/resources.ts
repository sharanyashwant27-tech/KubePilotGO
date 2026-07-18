import { api } from './client'

export type ResourceSummary = {
  name: string
  namespace?: string
  kind: string
  labels?: Record<string, string>
  createdAt?: string
  type?: string
  keys?: number
  clusterIP?: string
  phase?: string
  node?: string
  ready?: number
  replicas?: number
  status?: string
  storageClass?: string
  rules?: number
}

export async function listResourceKinds(): Promise<string[]> {
  const { data } = await api.get<{ kinds: string[] }>('/resources/kinds')
  return data.kinds
}

export async function listResources(params: {
  kind: string
  namespace?: string
  labelSelector?: string
  limit?: number
}): Promise<ResourceSummary[]> {
  const { data } = await api.get<{ items: ResourceSummary[] }>('/resources', { params })
  return data.items ?? []
}

export async function getResource(params: {
  kind: string
  namespace?: string
  name: string
}): Promise<Record<string, unknown>> {
  const { data } = await api.get<Record<string, unknown>>('/resources/item', { params })
  return data
}

export async function getResourceYaml(params: {
  kind: string
  namespace?: string
  name: string
}): Promise<string> {
  const { data } = await api.get<{ yaml: string }>('/resources/yaml', { params })
  return data.yaml
}
