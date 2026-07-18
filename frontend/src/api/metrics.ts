import { api } from './client'
import type { MetricPoint } from '../types'

export function toSeries(result: unknown): MetricPoint[] {
  const matrix = (result as { result?: Array<{ values?: [number, string][] }> })?.result
  if (!matrix || !Array.isArray(matrix) || matrix.length === 0) return []
  const values = matrix[0]?.values ?? []
  return values.map((pair) => ({
    t: new Date(pair[0] * 1000).toLocaleTimeString(),
    v: Number(pair[1]),
  }))
}

export type MetricPreset = {
  id: string
  name: string
  description: string
  query: string
  unit: string
}

export async function getMetricPresets() {
  const { data } = await api.get<{ items: MetricPreset[] }>('/metrics')
  return data.items ?? []
}

export async function queryRange(query: string, step = '30s') {
  const { data } = await api.get('/metrics/query_range', { params: { query, step } })
  return toSeries(data.result)
}
