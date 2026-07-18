import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'

const SELECTED_CLUSTER_KEY = 'kubepilotgo_selected_cluster_id'

type ClusterContextValue = {
  selectedClusterId: number | null
  setSelectedClusterId: (clusterId: number | null) => void
}

const ClusterContext = createContext<ClusterContextValue | undefined>(undefined)

function getStoredClusterId(): number | null {
  const value = localStorage.getItem(SELECTED_CLUSTER_KEY)
  if (!value) return null

  const clusterId = Number(value)
  return Number.isInteger(clusterId) && clusterId > 0 ? clusterId : null
}

export function ClusterProvider({ children }: { children: ReactNode }) {
  const [selectedClusterId, setSelectedClusterIdState] = useState<number | null>(getStoredClusterId)

  const setSelectedClusterId = useCallback((clusterId: number | null) => {
    if (clusterId === null) localStorage.removeItem(SELECTED_CLUSTER_KEY)
    else localStorage.setItem(SELECTED_CLUSTER_KEY, String(clusterId))
    setSelectedClusterIdState(clusterId)
  }, [])

  const value = useMemo(
    () => ({ selectedClusterId, setSelectedClusterId }),
    [selectedClusterId, setSelectedClusterId],
  )

  return <ClusterContext.Provider value={value}>{children}</ClusterContext.Provider>
}

export function useCluster() {
  const context = useContext(ClusterContext)
  if (!context) throw new Error('useCluster must be used within ClusterProvider')
  return context
}
