export type User = {
  id: number
  username: string
  role: string
}

export type Namespace = {
  name: string
  status?: string
  age?: string
}

export type Pod = {
  name: string
  namespace: string
  phase: string
  ready: number
  total: number
  restarts: number
  node: string
  age?: string
}

export type Deployment = {
  name: string
  namespace: string
  ready: number
  desired: number
  available: number
  age?: string
}

export type Service = {
  name: string
  namespace: string
  type: string
  clusterIP: string
  age?: string
}

export type Node = {
  name: string
  ready: string
  version: string
  osImage: string
  containerRuntime: string
  age?: string
}

export type ClusterInfo = {
  version: string
  platform: string
  goVersion: string
}

export type MetricPoint = {
  t: string
  v: number
}

export type AlertItem = {
  fingerprint?: string
  labels?: Record<string, string>
  annotations?: Record<string, string>
  status?: { state?: string } | string
}

export type HelmRelease = {
  name: string
  namespace: string
  chart: string
  status: string
  revision: number
}

export type DashboardEvent = {
  type: string
  reason: string
  message: string
  namespace: string
  object: string
  time: string
}

export type DashboardOverview = {
  title: string
  cluster: {
    version: string
    platform: string
    status: 'healthy' | 'warning' | 'critical' | string
  }
  health: {
    healthy: number
    warning: number
    critical: number
  }
  nodes: {
    total: number
    ready: number
    cpu: number
    memory: number
    pods: number
    namespaces: number
    cpuCapacity?: number
    cpuRequested?: number
    memoryCapacityBytes?: number
    memoryRequestedBytes?: number
  }
  workloads: {
    deployments: number
    replicaSets: number
    daemonSets: number
    statefulSets: number
    jobs: number
    cronJobs: number
  }
  recentAlerts: Array<Record<string, unknown>>
  recentEvents: DashboardEvent[]
  recentLogs: DashboardEvent[]
  resourceUsage: {
    cpuPercent: number
    memoryPercent: number
    podsRunning: number
    podsPending: number
    podsFailed: number
    podsSucceeded: number
  }
}
