import { api } from './client'

type YAMLInput = { yaml: string; dryRun?: boolean; force?: boolean }

export async function fetchYAML(kind: string, namespace: string, name: string) {
  return (await api.get<{ yaml: string }>('/yaml', { params: { kind, namespace, name } })).data.yaml
}
export async function validateYAML(input: YAMLInput) { return (await api.post('/yaml/validate', input)).data }
export async function applyYAML(input: YAMLInput) { return (await api.post('/yaml/apply', input)).data }
export async function diffYAML(input: YAMLInput) { return (await api.post('/yaml/diff', input)).data }
