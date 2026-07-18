export type NodeReadyStatus = 'True' | 'False' | 'Unknown' | string

export type NodeCondition = {
  type: string
  status: string
  reason?: string
  message?: string
  lastHeartbeatTime?: string
  lastTransitionTime?: string
}

export type NodeTaint = {
  key: string
  value?: string
  effect: string
  timeAdded?: string
}

export type NodeResourceQuantity = {
  cpu?: string
  memory?: string
  pods?: string
  ephemeralStorage?: string
  'ephemeral-storage'?: string
  [key: string]: string | undefined
}

export type NodeUsage = {
  cpuPercent?: number | null
  memoryPercent?: number | null
  diskPercent?: number | null
  cpuCores?: number | null
  memoryBytes?: number | null
  diskBytes?: number | null
}

export type ClusterNode = {
  name: string
  ready: NodeReadyStatus
  status?: string
  version?: string
  osImage?: string
  containerRuntime?: string
  architecture?: string
  kernelVersion?: string
  age?: string
  unschedulable?: boolean
  roles?: string[]
  labels?: Record<string, string>
  taints?: NodeTaint[]
  conditions?: NodeCondition[]
  capacity?: NodeResourceQuantity
  allocatable?: NodeResourceQuantity
  usage?: NodeUsage | null
  cpuCapacity?: string
  cpuAllocatable?: string
  cpuPercent?: number | null
  memoryCapacity?: string
  memoryAllocatable?: string
  memoryPercent?: number | null
  diskCapacity?: string
  diskAllocatable?: string
  diskPercent?: number | null
  createdAt?: string
}

export type ClusterNodeDetail = ClusterNode

export type DrainNodeOptions = {
  force?: boolean
  deleteEmptyDirData?: boolean
  gracePeriodSeconds?: number
}

export type NodeActionResult = {
  message?: string
  status?: string
  name?: string
  [key: string]: unknown
}

export type RebootNodePayload = {
  confirm: true
}
