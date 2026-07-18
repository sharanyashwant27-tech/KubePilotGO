import type { DashboardOverview } from '../types'
import { api } from './client'

export async function fetchDashboardOverview() {
  return (await api.get<DashboardOverview>('/dashboard/overview')).data
}
