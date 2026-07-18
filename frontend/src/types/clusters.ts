export type ManagedCluster = {
  id: number
  name: string
  server: string
  context: string
  source: string
  status: string
  lastCheckedAt?: string | null
  createdAt?: string
  updatedAt?: string
}

export type ClusterCertificate = {
  name: string
  subject: string
  issuer: string
  notBefore: string
  notAfter: string
  daysLeft: number
  expired: boolean
  source: string
}

export type ManagedClusterDetail = ManagedCluster & {
  health?: {
    overall: string
    message: string
    nodesReady?: number
    nodesNotReady?: number
    nodesTotal?: number
  }
  version?: {
    gitVersion: string
    platform: string
    goVersion: string
    major: string
    minor: string
  } | null
  apiServer?: {
    url: string
    reachable: boolean
    latencyMs?: number | null
  }
  certificates?: ClusterCertificate[]
}
