import type { AlertItem } from '../types'
import { api } from './client'

export type AlertAck = {
  id: number
  userId: number
  fingerprint: string
  alertName?: string
  severity?: string
  note?: string
  ackedAt: string
  expiresAt?: string
}

export type AlertHistoryItem = {
  id: number
  fingerprint: string
  alertName?: string
  severity?: string
  state?: string
  summary?: string
  seenAt: string
}

export type NotificationChannel = {
  id?: number
  name: string
  type: 'slack' | 'email' | 'webhook' | string
  config: string
  enabled: boolean
}

export async function fetchAlerts() {
  const { data } = await api.get<{
    items: AlertItem[]
    acknowledgements?: AlertAck[]
    ackedFingerprints?: Record<string, boolean>
  }>('/alerts')
  return data
}

export async function acknowledgeAlert(payload: {
  fingerprint: string
  alertName?: string
  severity?: string
  note?: string
  hours?: number
}) {
  return (await api.post<AlertAck>('/alerts/acknowledge', payload)).data
}

export async function fetchAlertHistory(limit = 100) {
  return (await api.get<{ items: AlertHistoryItem[] }>('/alerts/history', { params: { limit } })).data.items
}

export async function fetchAlertChannels() {
  return (await api.get<{ items: NotificationChannel[] }>('/alerts/channels')).data.items
}

export async function upsertAlertChannel(channel: NotificationChannel) {
  return (await api.post<NotificationChannel>('/alerts/channels', channel)).data
}

export async function deleteAlertChannel(id: number) {
  await api.delete(`/alerts/channels/${id}`)
}

export async function testAlertChannel(id: number) {
  return (await api.post(`/alerts/channels/${id}/test`)).data
}
