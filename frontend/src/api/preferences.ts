import { api } from './client'

export type Favorite = { id: number; resource: string; createdAt: string }
export type SavedFilter = { id: number; name: string; filter: string; createdAt: string; updatedAt: string }
export type AuditLog = {
  id: number
  userId?: number
  action: string
  resource?: string
  details?: string
  ipAddress?: string
  createdAt: string
}
export type NotificationSettings = { id: number; userId: number; settings: string }

export async function listFavorites() {
  return (await api.get<{ items: Favorite[] }>('/favorites')).data.items
}

export async function addFavorite(resource: string) {
  return (await api.post<Favorite>('/favorites', { resource })).data
}

export async function removeFavorite(id: number) {
  await api.delete(`/favorites/${id}`)
}

export async function listSavedFilters() {
  return (await api.get<{ items: SavedFilter[] }>('/saved-filters')).data.items
}

export async function saveFilter(name: string, filter: string) {
  return (await api.post<SavedFilter>('/saved-filters', { name, filter })).data
}

export async function deleteSavedFilter(id: number) {
  await api.delete(`/saved-filters/${id}`)
}

export async function getNotificationSettings() {
  return (await api.get<NotificationSettings>('/notification-settings')).data
}

export async function updateNotificationSettings(settings: string) {
  return (await api.put<NotificationSettings>('/notification-settings', { settings })).data
}

export async function listAuditLogs(limit = 100) {
  return (await api.get<{ items: AuditLog[] }>('/audit', { params: { limit } })).data.items
}
