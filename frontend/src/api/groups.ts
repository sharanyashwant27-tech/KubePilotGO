import { api } from './client'

export type Group = {
  id: number
  name: string
  description?: string
  permissions: string
}

export type GroupMember = { id: number; groupId: number; userId: number }

export async function listGroups() {
  return (await api.get<{ items: Group[] }>('/groups')).data.items
}

export async function createGroup(payload: { name: string; description?: string; permissions?: string[] }) {
  return (await api.post<Group>('/groups', payload)).data
}

export async function updateGroup(id: number, payload: { description?: string; permissions?: string[] }) {
  return (await api.put<Group>(`/groups/${id}`, payload)).data
}

export async function deleteGroup(id: number) {
  await api.delete(`/groups/${id}`)
}

export async function listGroupMembers(id: number) {
  return (await api.get<{ items: GroupMember[] }>(`/groups/${id}/members`)).data.items
}

export async function addGroupMember(groupId: number, userId: number) {
  await api.post(`/groups/${groupId}/members`, { userId })
}

export async function removeGroupMember(groupId: number, userId: number) {
  await api.delete(`/groups/${groupId}/members/${userId}`)
}
