import { api } from './client'

export type MonitoringComponent = {
  name: string
  url: string
  status: 'healthy' | 'unhealthy' | 'unavailable'
  statusCode?: number
  error?: string
}

export async function getMonitoringStatus() {
  const { data } = await api.get<{ components: MonitoringComponent[] }>('/monitoring/status')
  return data.components ?? []
}
