import { api } from './client'

export type AppUser = {
  id: number
  username: string
  role: string
  permissions: string
  createdAt?: string
}

export async function listUsers() {
  return (await api.get<{ items: AppUser[] }>('/users')).data.items
}

export async function createUser(payload: {
  username: string
  password: string
  role: string
  permissions?: string[]
}) {
  return (await api.post<AppUser>('/users', payload)).data
}

export async function updateUser(
  id: number,
  payload: { role?: string; password?: string; permissions?: string[] },
) {
  return (await api.put<AppUser>(`/users/${id}`, payload)).data
}

export async function deleteUser(id: number) {
  await api.delete(`/users/${id}`)
}

export async function listPermissions() {
  return (await api.get<{ items: string[] }>('/rbac/permissions')).data.items
}
