import Editor from '@monaco-editor/react'
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
  Divider,
  Drawer,
  FormControl,
  IconButton,
  InputLabel,
  LinearProgress,
  MenuItem,
  Paper,
  Select,
  Stack,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from '@mui/material'
import CloseIcon from '@mui/icons-material/Close'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useMemo, useState } from 'react'
import { fetchNodes } from '../../api/cluster'
import {
  apiErrorMessage,
  apiErrorStatus,
  deletePod,
  getPod,
  getPodEvents,
  getPodUsage,
  getPodYaml,
  listPods,
  restartPod,
} from '../../api/pods'
import { LogViewer } from '../../components/LogViewer'
import { NamespaceSelect } from '../../components/NamespaceSelect'
import { TerminalView } from '../../components/TerminalView'
import { useNamespace } from '../../hooks/useNamespace'
import type { PodContainerUsage, PodDetail, PodListItem, PodOwnerRef, PodResources } from '../../types/pods'

const PHASES = ['', 'Running', 'Pending', 'Succeeded', 'Failed', 'Unknown'] as const

function useDebouncedValue<T>(value: T, delayMs: number): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(value), delayMs)
    return () => window.clearTimeout(id)
  }, [value, delayMs])
  return debounced
}

function phaseColor(phase: string): 'default' | 'success' | 'warning' | 'error' | 'info' {
  switch (phase) {
    case 'Running':
      return 'success'
    case 'Pending':
      return 'warning'
    case 'Failed':
      return 'error'
    case 'Succeeded':
      return 'info'
    default:
      return 'default'
  }
}

function formatAge(value?: string): string {
  if (!value) return '—'
  const ms = Date.parse(value)
  if (Number.isNaN(ms)) return value
  const seconds = Math.max(0, Math.floor((Date.now() - ms) / 1000))
  if (seconds < 60) return `${seconds}s`
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h`
  return `${Math.floor(hours / 24)}d`
}

function formatOwner(owner?: PodOwnerRef | null, owners?: PodOwnerRef[]): string {
  const ref = owner ?? owners?.find((o) => o.controller) ?? owners?.[0]
  if (!ref) return '—'
  return `${ref.kind}/${ref.name}`
}

function formatResources(resources?: PodResources | null): string {
  if (!resources) return '—'
  const cpu = resources.cpuRequest || resources.cpuLimit
  const mem = resources.memoryRequest || resources.memoryLimit
  if (!cpu && !mem) return '—'
  const parts: string[] = []
  if (cpu) parts.push(cpu)
  if (mem) parts.push(mem)
  return parts.join(' / ')
}

function formatBytes(bytes?: number | null): string {
  if (bytes == null || bytes < 0 || Number.isNaN(bytes)) return '—'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  let v = bytes
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v < 10 && i > 0 ? v.toFixed(1) : Math.round(v)} ${units[i]}`
}

function formatCpu(millicores?: number | null, fallback?: string): string {
  if (millicores == null || Number.isNaN(millicores)) return fallback || '—'
  if (millicores >= 1000) return `${(millicores / 1000).toFixed(2)} cores`
  return `${Math.round(millicores)}m`
}

function usagePercent(used?: number | null, limit?: number | null): number | null {
  if (used == null || limit == null || limit <= 0) return null
  return Math.min(100, Math.max(0, (used / limit) * 100))
}

function UsageBar({
  label,
  valueLabel,
  percent,
}: {
  label: string
  valueLabel: string
  percent: number | null
}) {
  return (
    <Box sx={{ mb: 1.5 }}>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5, gap: 1 }}>
        <Typography variant="body2">{label}</Typography>
        <Typography variant="body2" color="text.secondary">
          {valueLabel}
          {percent != null ? ` · ${percent.toFixed(0)}%` : ''}
        </Typography>
      </Box>
      <LinearProgress
        variant={percent != null ? 'determinate' : 'indeterminate'}
        value={percent ?? undefined}
        sx={{ height: 8, borderRadius: 1 }}
      />
    </Box>
  )
}

function OverviewTab({ pod }: { pod: PodDetail }) {
  return (
    <Stack spacing={2}>
      <Box sx={{ display: 'grid', gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' }, gap: 1.5 }}>
        <Typography variant="body2"><strong>Namespace:</strong> {pod.namespace}</Typography>
        <Typography variant="body2"><strong>Phase:</strong> {pod.phase}</Typography>
        <Typography variant="body2"><strong>Ready:</strong> {pod.ready}/{pod.total}</Typography>
        <Typography variant="body2"><strong>Restarts:</strong> {pod.restarts}</Typography>
        <Typography variant="body2"><strong>Node:</strong> {pod.node || '—'}</Typography>
        <Typography variant="body2"><strong>Owner:</strong> {formatOwner(pod.owner, pod.owners)}</Typography>
        <Typography variant="body2"><strong>Age:</strong> {formatAge(pod.age || pod.createdAt || pod.startTime)}</Typography>
        <Typography variant="body2"><strong>Pod IP:</strong> {pod.podIP || pod.ip || '—'}</Typography>
        <Typography variant="body2"><strong>Host IP:</strong> {pod.hostIP || '—'}</Typography>
        <Typography variant="body2"><strong>QoS:</strong> {pod.qosClass || '—'}</Typography>
        <Typography variant="body2"><strong>Service account:</strong> {pod.serviceAccount || '—'}</Typography>
        <Typography variant="body2"><strong>Resources:</strong> {formatResources(pod.resources)}</Typography>
      </Box>

      {pod.containers && pod.containers.length > 0 && (
        <Box>
          <Typography variant="subtitle2" gutterBottom>
            Containers
          </Typography>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Image</TableCell>
                <TableCell>Ready</TableCell>
                <TableCell>Restarts</TableCell>
                <TableCell>State</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {pod.containers.map((c) => (
                <TableRow key={c.name}>
                  <TableCell>{c.name}</TableCell>
                  <TableCell sx={{ maxWidth: 220, overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {c.image || '—'}
                  </TableCell>
                  <TableCell>{c.ready ? 'Yes' : 'No'}</TableCell>
                  <TableCell>{c.restartCount ?? 0}</TableCell>
                  <TableCell>{c.state || c.stateReason || '—'}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      )}

      {pod.conditions && pod.conditions.length > 0 && (
        <Box>
          <Typography variant="subtitle2" gutterBottom>
            Conditions
          </Typography>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Type</TableCell>
                <TableCell>Status</TableCell>
                <TableCell>Reason</TableCell>
                <TableCell>Message</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {pod.conditions.map((c) => (
                <TableRow key={c.type}>
                  <TableCell>{c.type}</TableCell>
                  <TableCell>{c.status}</TableCell>
                  <TableCell>{c.reason || '—'}</TableCell>
                  <TableCell>{c.message || '—'}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Box>
      )}

      {pod.labels && Object.keys(pod.labels).length > 0 && (
        <Box>
          <Typography variant="subtitle2" gutterBottom>
            Labels
          </Typography>
          <Stack direction="row" spacing={0.75} useFlexGap sx={{ flexWrap: 'wrap' }}>
            {Object.entries(pod.labels).map(([k, v]) => (
              <Chip key={k} size="small" label={`${k}=${v}`} variant="outlined" />
            ))}
          </Stack>
        </Box>
      )}
    </Stack>
  )
}

function UsageTab({
  containers,
  totals,
  loading,
  unavailable,
  message,
}: {
  containers: PodContainerUsage[]
  totals?: { cpuMillicores?: number; memoryBytes?: number; cpu?: string; memory?: string }
  loading: boolean
  unavailable: boolean
  message?: string
}) {
  if (loading) {
    return (
      <Box sx={{ display: 'grid', placeItems: 'center', minHeight: 160 }}>
        <CircularProgress size={28} />
      </Box>
    )
  }

  if (unavailable) {
    return (
      <Alert severity="warning">
        {message || 'Metrics unavailable. The metrics.k8s.io API may not be installed or reachable.'}
      </Alert>
    )
  }

  if (containers.length === 0) {
    return <Alert severity="info">No container usage data reported for this pod.</Alert>
  }

  return (
    <Stack spacing={2}>
      {(totals?.cpuMillicores != null || totals?.memoryBytes != null || totals?.cpu || totals?.memory) && (
        <Paper variant="outlined" sx={{ p: 2 }}>
          <Typography variant="subtitle2" gutterBottom>
            Pod totals
          </Typography>
          <Typography variant="body2">
            CPU: {formatCpu(totals.cpuMillicores, totals.cpu)} · Memory:{' '}
            {totals.memoryBytes != null ? formatBytes(totals.memoryBytes) : totals.memory || '—'}
          </Typography>
        </Paper>
      )}
      {containers.map((c) => {
        const cpuPct = usagePercent(c.cpuMillicores, c.cpuLimitMillicores)
        const memPct = usagePercent(c.memoryBytes, c.memoryLimitBytes)
        return (
          <Paper key={c.name} variant="outlined" sx={{ p: 2 }}>
            <Typography variant="subtitle2" gutterBottom>
              {c.name}
            </Typography>
            <UsageBar
              label="CPU"
              valueLabel={formatCpu(c.cpuMillicores, c.cpu)}
              percent={cpuPct}
            />
            <UsageBar
              label="Memory"
              valueLabel={
                c.memoryBytes != null ? formatBytes(c.memoryBytes) : c.memory || '—'
              }
              percent={memPct}
            />
          </Paper>
        )
      })}
    </Stack>
  )
}

type SelectedPod = { namespace: string; name: string }

export function PodsPage() {
  const qc = useQueryClient()
  const { namespace, setNamespace } = useNamespace('all')
  const [search, setSearch] = useState('')
  const [phase, setPhase] = useState('')
  const [node, setNode] = useState('')
  const debouncedSearch = useDebouncedValue(search.trim(), 300)

  const [selected, setSelected] = useState<SelectedPod | null>(null)
  const [tab, setTab] = useState(0)
  const [deleteTarget, setDeleteTarget] = useState<SelectedPod | null>(null)
  const [restartTarget, setRestartTarget] = useState<SelectedPod | null>(null)
  const [actionError, setActionError] = useState('')
  const [actionInfo, setActionInfo] = useState('')

  const pods = useQuery({
    queryKey: ['pods', namespace, debouncedSearch, phase, node],
    queryFn: () =>
      listPods({
        namespace: namespace === 'all' ? 'all' : namespace,
        search: debouncedSearch || undefined,
        phase: phase || undefined,
        node: node || undefined,
      }),
    refetchInterval: 15000,
  })

  const nodes = useQuery({
    queryKey: ['nodes'],
    queryFn: fetchNodes,
    retry: false,
  })

  const detail = useQuery({
    queryKey: ['pod', selected?.namespace, selected?.name],
    queryFn: () => getPod(selected!.namespace, selected!.name),
    enabled: selected != null,
  })

  const yaml = useQuery({
    queryKey: ['pod-yaml', selected?.namespace, selected?.name],
    queryFn: () => getPodYaml(selected!.namespace, selected!.name),
    enabled: selected != null && tab === 3,
  })

  const events = useQuery({
    queryKey: ['pod-events', selected?.namespace, selected?.name],
    queryFn: () => getPodEvents(selected!.namespace, selected!.name),
    enabled: selected != null && tab === 4,
    refetchInterval: tab === 4 ? 10000 : false,
  })

  const usage = useQuery({
    queryKey: ['pod-usage', selected?.namespace, selected?.name],
    queryFn: () => getPodUsage(selected!.namespace, selected!.name),
    enabled: selected != null && tab === 5,
    retry: false,
    refetchInterval: tab === 5 ? 15000 : false,
  })

  const deleteMutation = useMutation({
    mutationFn: ({ namespace: ns, name }: SelectedPod) => deletePod(ns, name),
    onSuccess: () => {
      setActionError('')
      setActionInfo('Pod delete requested')
      setDeleteTarget(null)
      setSelected(null)
      qc.invalidateQueries({ queryKey: ['pods'] })
    },
    onError: (e: unknown) => {
      setActionError(apiErrorMessage(e, 'Failed to delete pod'))
    },
  })

  const restartMutation = useMutation({
    mutationFn: ({ namespace: ns, name }: SelectedPod) => restartPod(ns, name),
    onSuccess: () => {
      setActionError('')
      setActionInfo('Pod restart requested — controller will recreate the pod')
      setRestartTarget(null)
      setSelected(null)
      qc.invalidateQueries({ queryKey: ['pods'] })
    },
    onError: (e: unknown) => {
      const status = apiErrorStatus(e)
      if (status === 409) {
        setActionError(
          apiErrorMessage(
            e,
            'Cannot restart: this pod has no owning controller. Deleting it would permanently remove the workload.',
          ),
        )
      } else {
        setActionError(apiErrorMessage(e, 'Failed to restart pod'))
      }
    },
  })

  const nodeOptions = useMemo(() => {
    const fromApi = (nodes.data ?? []).map((n) => n.name)
    const fromPods = (pods.data ?? []).map((p) => p.node).filter(Boolean)
    return Array.from(new Set([...fromApi, ...fromPods])).sort()
  }, [nodes.data, pods.data])

  const openPod = (p: PodListItem) => {
    setActionError('')
    setActionInfo('')
    setTab(0)
    setSelected({ namespace: p.namespace, name: p.name })
  }

  const closeDrawer = () => {
    setSelected(null)
    setTab(0)
  }

  const usageUnavailable =
    usage.isError ||
    apiErrorStatus(usage.error) === 503 ||
    usage.data?.available === false

  const usageMessage = usage.isError
    ? apiErrorMessage(usage.error, 'Metrics unavailable')
    : usage.data?.message

  return (
    <Box>
      <Box
        sx={{
          mb: 3,
          py: 2,
          borderTop: '2px solid #0B3D5C',
          borderBottom: '2px solid #0B3D5C',
          textAlign: 'center',
        }}
      >
        <Typography variant="h4">Pods</Typography>
        <Typography color="text.secondary">
          Module 3 — browse, inspect, logs, exec, YAML, events, and usage
        </Typography>
      </Box>

      {actionInfo && (
        <Alert severity="success" sx={{ mb: 2 }} onClose={() => setActionInfo('')}>
          {actionInfo}
        </Alert>
      )}
      {actionError && !deleteTarget && !restartTarget && (
        <Alert severity="error" sx={{ mb: 2 }} onClose={() => setActionError('')}>
          {actionError}
        </Alert>
      )}

      <Paper sx={{ p: 2, mb: 2 }}>
        <Stack direction={{ xs: 'column', md: 'row' }} spacing={1.5} useFlexGap sx={{ flexWrap: 'wrap' }}>
          <NamespaceSelect value={namespace} onChange={setNamespace} includeAll />
          <TextField
            size="small"
            label="Search"
            placeholder="Name or label…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            sx={{ minWidth: 200 }}
          />
          <FormControl size="small" sx={{ minWidth: 140 }}>
            <InputLabel>Phase</InputLabel>
            <Select label="Phase" value={phase} onChange={(e) => setPhase(e.target.value)}>
              {PHASES.map((p) => (
                <MenuItem key={p || 'all'} value={p}>
                  {p || 'All phases'}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <FormControl size="small" sx={{ minWidth: 180 }}>
            <InputLabel>Node</InputLabel>
            <Select label="Node" value={node} onChange={(e) => setNode(e.target.value)}>
              <MenuItem value="">All nodes</MenuItem>
              {nodeOptions.map((n) => (
                <MenuItem key={n} value={n}>
                  {n}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Stack>
      </Paper>

      <Paper sx={{ p: 2 }}>
        {pods.isLoading && (
          <Box sx={{ display: 'grid', placeItems: 'center', py: 6 }}>
            <CircularProgress />
          </Box>
        )}
        {pods.isError && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {apiErrorMessage(pods.error, 'Failed to load pods')}
          </Alert>
        )}
        {!pods.isLoading && (
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                {namespace === 'all' && <TableCell>Namespace</TableCell>}
                <TableCell>Status</TableCell>
                <TableCell>Ready</TableCell>
                <TableCell>Restarts</TableCell>
                <TableCell>Node</TableCell>
                <TableCell>Owner</TableCell>
                <TableCell>Resources</TableCell>
                <TableCell>Age</TableCell>
                <TableCell align="right">Actions</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {(pods.data ?? []).map((p) => (
                <TableRow
                  key={`${p.namespace}/${p.name}`}
                  hover
                  selected={selected?.namespace === p.namespace && selected?.name === p.name}
                  onClick={() => openPod(p)}
                  sx={{ cursor: 'pointer' }}
                >
                  <TableCell>{p.name}</TableCell>
                  {namespace === 'all' && <TableCell>{p.namespace}</TableCell>}
                  <TableCell>
                    <Chip size="small" label={p.phase || 'Unknown'} color={phaseColor(p.phase)} />
                  </TableCell>
                  <TableCell>
                    {p.ready}/{p.total}
                  </TableCell>
                  <TableCell>{p.restarts}</TableCell>
                  <TableCell>{p.node || '—'}</TableCell>
                  <TableCell>{formatOwner(p.owner, p.owners)}</TableCell>
                  <TableCell>{formatResources(p.resources)}</TableCell>
                  <TableCell>{formatAge(p.age || p.createdAt)}</TableCell>
                  <TableCell align="right" onClick={(e) => e.stopPropagation()}>
                    <Button
                      size="small"
                      color="warning"
                      onClick={() => {
                        setActionError('')
                        setRestartTarget({ namespace: p.namespace, name: p.name })
                      }}
                    >
                      Restart
                    </Button>
                    <Button
                      size="small"
                      color="error"
                      onClick={() => {
                        setActionError('')
                        setDeleteTarget({ namespace: p.namespace, name: p.name })
                      }}
                    >
                      Delete
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
              {(pods.data ?? []).length === 0 && !pods.isError && (
                <TableRow>
                  <TableCell colSpan={namespace === 'all' ? 10 : 9}>
                    No pods match the current filters
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        )}
      </Paper>

      <Drawer
        anchor="right"
        open={selected != null}
        onClose={closeDrawer}
        slotProps={{ paper: { sx: { width: { xs: '100%', sm: 720, md: 860 }, p: 0 } } }}
      >
        {selected && (
          <Box sx={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
            <Box sx={{ px: 2.5, pt: 2, pb: 1 }}>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 1 }}>
                <Box>
                  <Typography variant="h6">{selected.name}</Typography>
                  <Typography variant="body2" color="text.secondary">
                    {selected.namespace}
                  </Typography>
                </Box>
                <IconButton aria-label="Close" onClick={closeDrawer} size="small">
                  <CloseIcon />
                </IconButton>
              </Box>
              <Stack direction="row" spacing={1} sx={{ mt: 1.5 }}>
                <Button
                  size="small"
                  color="warning"
                  variant="outlined"
                  onClick={() => {
                    setActionError('')
                    setRestartTarget(selected)
                  }}
                >
                  Restart
                </Button>
                <Button
                  size="small"
                  color="error"
                  variant="outlined"
                  onClick={() => {
                    setActionError('')
                    setDeleteTarget(selected)
                  }}
                >
                  Delete
                </Button>
              </Stack>
              <Tabs
                value={tab}
                onChange={(_, v: number) => setTab(v)}
                variant="scrollable"
                scrollButtons="auto"
                sx={{ mt: 1 }}
              >
                <Tab label="Overview" />
                <Tab label="Logs" />
                <Tab label="Terminal" />
                <Tab label="YAML" />
                <Tab label="Events" />
                <Tab label="Usage" />
              </Tabs>
              <Divider />
            </Box>

            <Box sx={{ px: 2.5, py: 2, flex: 1, overflow: 'auto' }}>
              {tab === 0 && (
                <>
                  {detail.isLoading && <CircularProgress size={28} />}
                  {detail.isError && (
                    <Alert severity="error">{apiErrorMessage(detail.error, 'Failed to load pod')}</Alert>
                  )}
                  {detail.data && <OverviewTab pod={detail.data} />}
                </>
              )}

              {tab === 1 && <LogViewer namespace={selected.namespace} pod={selected.name} />}

              {tab === 2 && <TerminalView namespace={selected.namespace} pod={selected.name} />}

              {tab === 3 && (
                <>
                  {yaml.isLoading && <CircularProgress size={28} />}
                  {yaml.isError && (
                    <Alert severity="error">{apiErrorMessage(yaml.error, 'Failed to load YAML')}</Alert>
                  )}
                  {yaml.data != null && !yaml.isLoading && (
                    <Editor
                      height="520px"
                      language="yaml"
                      value={yaml.data}
                      theme="vs-dark"
                      options={{
                        readOnly: true,
                        minimap: { enabled: false },
                        fontFamily: 'IBM Plex Mono, Menlo, monospace',
                        fontSize: 13,
                        scrollBeyondLastLine: false,
                      }}
                    />
                  )}
                </>
              )}

              {tab === 4 && (
                <>
                  {events.isLoading && <CircularProgress size={28} />}
                  {events.isError && (
                    <Alert severity="error">{apiErrorMessage(events.error, 'Failed to load events')}</Alert>
                  )}
                  {!events.isLoading && !events.isError && (
                    <Table size="small">
                      <TableHead>
                        <TableRow>
                          <TableCell>Type</TableCell>
                          <TableCell>Reason</TableCell>
                          <TableCell>Message</TableCell>
                          <TableCell>Count</TableCell>
                          <TableCell>Time</TableCell>
                        </TableRow>
                      </TableHead>
                      <TableBody>
                        {(events.data ?? []).map((ev, i) => (
                          <TableRow key={`${ev.reason}-${ev.lastTimestamp ?? ev.eventTime ?? i}`}>
                            <TableCell>
                              <Chip
                                size="small"
                                label={ev.type || 'Normal'}
                                color={ev.type === 'Warning' ? 'warning' : 'default'}
                              />
                            </TableCell>
                            <TableCell>{ev.reason}</TableCell>
                            <TableCell sx={{ maxWidth: 320 }}>{ev.message}</TableCell>
                            <TableCell>{ev.count ?? 1}</TableCell>
                            <TableCell>
                              {ev.lastTimestamp || ev.eventTime || ev.firstTimestamp || '—'}
                            </TableCell>
                          </TableRow>
                        ))}
                        {(events.data ?? []).length === 0 && (
                          <TableRow>
                            <TableCell colSpan={5}>No events for this pod</TableCell>
                          </TableRow>
                        )}
                      </TableBody>
                    </Table>
                  )}
                </>
              )}

              {tab === 5 && (
                <UsageTab
                  containers={usage.data?.containers ?? []}
                  totals={{
                    cpuMillicores: usage.data?.cpuMillicores,
                    memoryBytes: usage.data?.memoryBytes,
                    cpu: usage.data?.cpu,
                    memory: usage.data?.memory,
                  }}
                  loading={usage.isLoading}
                  unavailable={usageUnavailable}
                  message={usageMessage}
                />
              )}
            </Box>
          </Box>
        )}
      </Drawer>

      <Dialog open={deleteTarget != null} onClose={() => !deleteMutation.isPending && setDeleteTarget(null)}>
        <DialogTitle>Delete pod?</DialogTitle>
        <DialogContent>
          <DialogContentText>
            This will permanently delete{' '}
            <strong>
              {deleteTarget?.namespace}/{deleteTarget?.name}
            </strong>
            . If the pod is owned by a controller it may be recreated; otherwise it will be gone.
          </DialogContentText>
          {actionError && (
            <Alert severity="error" sx={{ mt: 2 }}>
              {actionError}
            </Alert>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteTarget(null)} disabled={deleteMutation.isPending}>
            Cancel
          </Button>
          <Button
            color="error"
            variant="contained"
            disabled={deleteMutation.isPending || deleteTarget == null}
            onClick={() => deleteTarget && deleteMutation.mutate(deleteTarget)}
          >
            {deleteMutation.isPending ? 'Deleting…' : 'Delete'}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={restartTarget != null} onClose={() => !restartMutation.isPending && setRestartTarget(null)}>
        <DialogTitle>Restart pod?</DialogTitle>
        <DialogContent>
          <DialogContentText>
            Restart deletes{' '}
            <strong>
              {restartTarget?.namespace}/{restartTarget?.name}
            </strong>{' '}
            so its owning controller (Deployment, ReplicaSet, StatefulSet, DaemonSet, Job, etc.) can recreate
            it. Standalone pods without a controller owner cannot be restarted and will return an error
            instead of being silently destroyed.
          </DialogContentText>
          {actionError && (
            <Alert severity="error" sx={{ mt: 2 }}>
              {actionError}
            </Alert>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRestartTarget(null)} disabled={restartMutation.isPending}>
            Cancel
          </Button>
          <Button
            color="warning"
            variant="contained"
            disabled={restartMutation.isPending || restartTarget == null}
            onClick={() => restartTarget && restartMutation.mutate(restartTarget)}
          >
            {restartMutation.isPending ? 'Restarting…' : 'Restart'}
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
