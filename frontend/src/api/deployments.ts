import { api } from './client'

export type Deployment = {
  name: string
  namespace: string
  image: string
  ready: number
  desired: number
  available: number
  updated?: number
  unavailable?: number
  createdAt?: string
}

export type DeploymentInput = {
  namespace: string
  name: string
  image: string
  replicas?: number
  container?: string
}

export async function listDeployments(namespace?: string) {
  return (await api.get<{ items: Deployment[] }>('/deployments', { params: { namespace } })).data.items ?? []
}
export async function createDeployment(input: DeploymentInput) {
  return (await api.post<Deployment>('/deployments', input)).data
}
export async function updateDeployment(input: DeploymentInput) {
  return (await api.put<Deployment>('/deployments', input)).data
}
export async function deleteDeployment(namespace: string, name: string) {
  await api.delete('/deployments', { params: { namespace, name } })
}
export async function scaleDeployment(namespace: string, name: string, replicas: number) {
  return (await api.post<Deployment>('/deployments/scale', { namespace, name, replicas })).data
}
export async function restartDeployment(namespace: string, name: string) {
  return (await api.post<Deployment>('/deployments/restart', { namespace, name })).data
}
export async function rollbackDeployment(namespace: string, name: string, revision: string) {
  return (await api.post<Deployment>('/deployments/rollback', { namespace, name, revision })).data
}
export async function updateDeploymentImage(namespace: string, name: string, image: string, container?: string) {
  return (await api.post<Deployment>('/deployments/image', { namespace, name, image, container })).data
}
export type ReplicaSetHistory = { name: string; revision: string; replicas: number; ready: number; createdAt?: string }
export async function getDeploymentHistory(namespace: string, name: string) {
  return (await api.get<{ items: ReplicaSetHistory[] }>('/deployments/history', { params: { namespace, name } })).data.items ?? []
}
