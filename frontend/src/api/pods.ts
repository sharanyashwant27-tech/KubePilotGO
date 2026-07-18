import type {
  PodDetail,
  PodEventsResponse,
  PodListParams,
  PodListResponse,
  PodUsage,
  PodYamlResponse,
} from '../types/pods'
import { api } from './client'

export async function listPods(params: PodListParams = {}) {
  const { data } = await api.get<PodListResponse>('/pods', {
    params: {
      namespace: params.namespace || undefined,
      search: params.search || undefined,
      phase: params.phase || undefined,
      node: params.node || undefined,
    },
  })
  return data.items ?? []
}

export async function getPod(namespace: string, name: string) {
  return (
    await api.get<PodDetail>('/pods', {
      params: { namespace, name },
    })
  ).data
}

export async function deletePod(namespace: string, name: string, gracePeriodSeconds?: number) {
  await api.delete('/pods', {
    params: {
      namespace,
      name,
      ...(gracePeriodSeconds != null ? { gracePeriodSeconds } : {}),
    },
  })
}

export async function restartPod(namespace: string, name: string) {
  return (
    await api.post<{ status?: string; message?: string }>('/pods/restart', {
      namespace,
      name,
    })
  ).data
}

export async function getPodLogs(namespace: string, name: string, opts?: { container?: string; tail?: number }) {
  return (
    await api.get<{ namespace: string; name: string; lines: string[]; raw: string }>('/pods/logs', {
      params: {
        namespace,
        name,
        container: opts?.container,
        tail: opts?.tail,
      },
    })
  ).data
}

export async function downloadPodLogs(namespace: string, name: string, opts?: { container?: string; regex?: string }) {
  const response = await api.get('/logs/download', {
    params: { namespace, name, container: opts?.container, regex: opts?.regex, timestamps: true },
    responseType: 'blob',
  })
  const url = URL.createObjectURL(response.data)
  const link = document.createElement('a')
  link.href = url
  link.download = `${name}.log`
  link.click()
  URL.revokeObjectURL(url)
}

export async function getPodYaml(namespace: string, name: string) {
  const data = (
    await api.get<PodYamlResponse | string>('/pods/yaml', {
      params: { namespace, name },
    })
  ).data
  if (typeof data === 'string') return data
  return data.yaml ?? ''
}

export async function getPodEvents(namespace: string, name: string) {
  const data = (
    await api.get<PodEventsResponse>('/pods/events', {
      params: { namespace, name },
    })
  ).data
  return data.items ?? []
}

export async function getPodUsage(namespace: string, name: string) {
  return (
    await api.get<PodUsage>('/pods/usage', {
      params: { namespace, name },
    })
  ).data
}

export function apiErrorMessage(error: unknown, fallback = 'Request failed'): string {
  const err = error as { response?: { data?: { error?: string; message?: string } }; message?: string }
  return err?.response?.data?.error ?? err?.response?.data?.message ?? err?.message ?? fallback
}

export function apiErrorStatus(error: unknown): number | undefined {
  const err = error as { response?: { status?: number } }
  return err?.response?.status
}
