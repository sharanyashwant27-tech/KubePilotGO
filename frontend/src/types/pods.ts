export type PodOwnerRef = {
  kind: string
  name: string
  apiVersion?: string
  uid?: string
  controller?: boolean
}

export type PodResources = {
  cpuRequest?: string
  cpuLimit?: string
  memoryRequest?: string
  memoryLimit?: string
  cpuRequestMillicores?: number
  cpuLimitMillicores?: number
  memoryRequestBytes?: number
  memoryLimitBytes?: number
}

export type PodListItem = {
  name: string
  namespace: string
  phase: string
  ready: number
  total: number
  restarts: number
  node: string
  age?: string
  createdAt?: string
  owner?: PodOwnerRef | null
  owners?: PodOwnerRef[]
  resources?: PodResources | null
  ip?: string
  qosClass?: string
}

export type PodContainerStatus = {
  name: string
  image?: string
  ready?: boolean
  restartCount?: number
  state?: string
  stateReason?: string
  started?: boolean
}

export type PodCondition = {
  type: string
  status: string
  reason?: string
  message?: string
  lastTransitionTime?: string
}

export type PodDetail = PodListItem & {
  uid?: string
  labels?: Record<string, string>
  annotations?: Record<string, string>
  containers?: PodContainerStatus[]
  initContainers?: PodContainerStatus[]
  conditions?: PodCondition[]
  startTime?: string
  hostIP?: string
  podIP?: string
  serviceAccount?: string
  priorityClassName?: string
  nodeSelector?: Record<string, string>
}

export type PodEvent = {
  type: string
  reason: string
  message: string
  count?: number
  firstTimestamp?: string
  lastTimestamp?: string
  eventTime?: string
  source?: string
  involvedObject?: string
}

export type PodContainerUsage = {
  name: string
  cpu?: string
  memory?: string
  cpuMillicores?: number
  memoryBytes?: number
  cpuLimitMillicores?: number | null
  memoryLimitBytes?: number | null
}

export type PodUsage = {
  namespace?: string
  name?: string
  available?: boolean
  timestamp?: string
  containers: PodContainerUsage[]
  cpu?: string
  memory?: string
  cpuMillicores?: number
  memoryBytes?: number
  message?: string
}

export type PodListParams = {
  namespace?: string
  search?: string
  phase?: string
  node?: string
}

export type PodListResponse = {
  items: PodListItem[]
}

export type PodYamlResponse = {
  yaml: string
}

export type PodEventsResponse = {
  items: PodEvent[]
}
