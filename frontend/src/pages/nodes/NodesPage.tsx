import {
  Alert,
  Box,
  Button,
  Checkbox,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Drawer,
  FormControl,
  FormControlLabel,
  InputLabel,
  LinearProgress,
  MenuItem,
  Paper,
  Select,
  Snackbar,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import {
  cordonNode,
  drainNode,
  getNode,
  listNodes,
  rebootNode,
  uncordonNode,
} from '../../api/nodes'
import { StatCard } from '../../components/StatCard'
import type { ClusterNode, ClusterNodeDetail, DrainNodeOptions } from '../../types/nodes'

type StatusFilter = 'all' | 'ready' | 'notReady' | 'schedulingDisabled'
type Feedback = { severity: 'success' | 'error'; message: string } | null

function apiErrorMessage(e: unknown, fallback: string): string {
  const err = e as { response?: { data?: { error?: string; message?: string } }; message?: string }
  return err?.response?.data?.error ?? err?.response?.data?.message ?? err?.message ?? fallback
}

function isReady(node: ClusterNode): boolean {
  const ready = (node.ready ?? node.status ?? '').toString()
  return ready === 'True' || ready.toLowerCase() === 'ready'
}

function isUnschedulable(node: ClusterNode): boolean {
  return Boolean(node.unschedulable)
}

function readyLabel(node: ClusterNode): string {
  if (isReady(node)) return 'Ready'
  const raw = (node.ready ?? node.status ?? 'Unknown').toString()
  if (raw === 'False') return 'NotReady'
  return raw
}

function readyColor(node: ClusterNode): 'success' | 'error' | 'warning' | 'default' {
  if (isReady(node)) return 'success'
  const raw = (node.ready ?? node.status ?? '').toString()
  if (raw === 'False' || raw.toLowerCase() === 'notready') return 'error'
  return 'warning'
}

function clampPercent(value: number | null | undefined): number | null {
  if (value == null || Number.isNaN(value)) return null
  return Math.max(0, Math.min(100, value))
}

function cpuPercent(node: ClusterNode): number | null {
  return clampPercent(node.cpuPercent ?? node.usage?.cpuPercent)
}

function memoryPercent(node: ClusterNode): number | null {
  return clampPercent(node.memoryPercent ?? node.usage?.memoryPercent)
}

function diskPercent(node: ClusterNode): number | null {
  return clampPercent(node.diskPercent ?? node.usage?.diskPercent)
}

function formatPercent(value: number | null | undefined): string {
  if (value == null) return '—'
  return `${value.toFixed(value >= 10 ? 0 : 1)}%`
}

function resourceValue(
  resources: ClusterNode['capacity'] | ClusterNode['allocatable'] | undefined,
  key: 'cpu' | 'memory' | 'ephemeral-storage' | 'pods',
): string {
  if (!resources) return '—'
  if (key === 'ephemeral-storage') {
    return resources.ephemeralStorage ?? resources['ephemeral-storage'] ?? '—'
  }
  return resources[key] ?? '—'
}

function UsageBar({ label, value, color }: { label: string; value: number | null; color?: 'primary' | 'secondary' | 'warning' }) {
  return (
    <Box sx={{ mb: 1.5 }}>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5 }}>
        <Typography variant="body2">{label}</Typography>
        <Typography variant="body2" color="text.secondary">
          {formatPercent(value)}
        </Typography>
      </Box>
      {value == null ? (
        <Typography variant="caption" color="text.secondary">
          Metrics unavailable
        </Typography>
      ) : (
        <LinearProgress
          variant="determinate"
          value={value}
          color={color ?? 'primary'}
          sx={{ height: 8, borderRadius: 1 }}
        />
      )}
    </Box>
  )
}

function KeyValueChips({ entries }: { entries: Record<string, string> | undefined }) {
  const list = Object.entries(entries ?? {})
  if (list.length === 0) {
    return <Typography color="text.secondary">None</Typography>
  }
  return (
    <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap' }}>
      {list.map(([k, v]) => (
        <Chip key={`${k}=${v}`} size="small" label={v ? `${k}=${v}` : k} variant="outlined" />
      ))}
    </Stack>
  )
}

export function NodesPage() {
  const qc = useQueryClient()
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [selectedName, setSelectedName] = useState<string | null>(null)
  const [drainOpen, setDrainOpen] = useState(false)
  const [rebootOpen, setRebootOpen] = useState(false)
  const [drainForce, setDrainForce] = useState(false)
  const [drainEmptyDir, setDrainEmptyDir] = useState(false)
  const [drainGrace, setDrainGrace] = useState(30)
  const [drainConfirm, setDrainConfirm] = useState(false)
  const [rebootTyped, setRebootTyped] = useState('')
  const [rebootChecked, setRebootChecked] = useState(false)
  const [feedback, setFeedback] = useState<Feedback>(null)

  const nodes = useQuery({
    queryKey: ['nodes'],
    queryFn: listNodes,
    refetchInterval: 15000,
    retry: false,
  })

  const detail = useQuery({
    queryKey: ['node', selectedName],
    queryFn: () => getNode(selectedName!),
    enabled: selectedName != null,
    refetchInterval: 15000,
    retry: false,
  })

  const invalidateNodes = () => {
    void qc.invalidateQueries({ queryKey: ['nodes'] })
    if (selectedName) void qc.invalidateQueries({ queryKey: ['node', selectedName] })
  }

  const cordonMutation = useMutation({
    mutationFn: (name: string) => cordonNode(name),
    onSuccess: () => {
      setFeedback({ severity: 'success', message: 'Node cordoned' })
      invalidateNodes()
    },
    onError: (e: unknown) => setFeedback({ severity: 'error', message: apiErrorMessage(e, 'Failed to cordon node') }),
  })

  const uncordonMutation = useMutation({
    mutationFn: (name: string) => uncordonNode(name),
    onSuccess: () => {
      setFeedback({ severity: 'success', message: 'Node uncordoned' })
      invalidateNodes()
    },
    onError: (e: unknown) => setFeedback({ severity: 'error', message: apiErrorMessage(e, 'Failed to uncordon node') }),
  })

  const drainMutation = useMutation({
    mutationFn: ({ name, options }: { name: string; options: DrainNodeOptions }) => drainNode(name, options),
    onSuccess: () => {
      setDrainOpen(false)
      resetDrainForm()
      setFeedback({ severity: 'success', message: 'Node drain started' })
      invalidateNodes()
    },
    onError: (e: unknown) => setFeedback({ severity: 'error', message: apiErrorMessage(e, 'Failed to drain node') }),
  })

  const rebootMutation = useMutation({
    mutationFn: (name: string) => rebootNode(name, { confirm: true }),
    onSuccess: () => {
      setRebootOpen(false)
      resetRebootForm()
      setFeedback({ severity: 'success', message: 'Node reboot requested' })
      invalidateNodes()
    },
    onError: (e: unknown) => setFeedback({ severity: 'error', message: apiErrorMessage(e, 'Failed to reboot node') }),
  })

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    return (nodes.data ?? []).filter((n) => {
      if (statusFilter === 'ready' && !isReady(n)) return false
      if (statusFilter === 'notReady' && isReady(n)) return false
      if (statusFilter === 'schedulingDisabled' && !isUnschedulable(n)) return false
      if (!q) return true
      const labelHit = Object.entries(n.labels ?? {}).some(
        ([k, v]) => k.toLowerCase().includes(q) || v.toLowerCase().includes(q),
      )
      return n.name.toLowerCase().includes(q) || labelHit || (n.version ?? '').toLowerCase().includes(q)
    })
  }, [nodes.data, search, statusFilter])

  const summary = useMemo(() => {
    const items = nodes.data ?? []
    const ready = items.filter(isReady).length
    const cordoned = items.filter(isUnschedulable).length
    return { total: items.length, ready, cordoned, notReady: items.length - ready }
  }, [nodes.data])

  const selected: ClusterNodeDetail | ClusterNode | undefined =
    detail.data ?? (nodes.data ?? []).find((n) => n.name === selectedName)

  function resetDrainForm() {
    setDrainForce(false)
    setDrainEmptyDir(false)
    setDrainGrace(30)
    setDrainConfirm(false)
  }

  function resetRebootForm() {
    setRebootTyped('')
    setRebootChecked(false)
  }

  function openDrain() {
    resetDrainForm()
    setDrainOpen(true)
  }

  function openReboot() {
    resetRebootForm()
    setRebootOpen(true)
  }

  const actionBusy =
    cordonMutation.isPending ||
    uncordonMutation.isPending ||
    drainMutation.isPending ||
    rebootMutation.isPending

  const rebootConfirmed =
    rebootChecked && selectedName != null && rebootTyped.trim() === selectedName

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
        <Typography variant="h4">Nodes</Typography>
        <Typography color="text.secondary">Module 2 — status, capacity, cordon, drain, and reboot</Typography>
      </Box>

      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, 1fr)' }, mb: 3 }}>
        <StatCard
          label="Total"
          value={summary.total}
          hint="All nodes · open clusters"
          accent="#0B3D5C"
          to="/clusters"
        />
        <StatCard
          label="Ready"
          value={summary.ready}
          hint="Healthy nodes · open monitoring"
          accent="#1F8A70"
          to="/monitoring"
        />
        <StatCard
          label="Not Ready"
          value={summary.notReady}
          hint="Unhealthy nodes · open alerts"
          accent="#B42318"
          to="/alerts"
        />
        <StatCard
          label="Cordoned"
          value={summary.cordoned}
          hint="Scheduling disabled · open pods"
          accent="#C9852A"
          to="/pods"
        />
      </Box>

      {nodes.isError && (
        <Alert severity="warning" sx={{ mb: 2 }}>
          Unable to list nodes. Mount a valid kubeconfig or check API connectivity.
        </Alert>
      )}

      <Paper sx={{ p: 2, mb: 2 }}>
        <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ mb: 2 }}>
          <TextField
            size="small"
            label="Search"
            placeholder="Name, label, or version"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            sx={{ minWidth: 240, flex: 1 }}
          />
          <FormControl size="small" sx={{ minWidth: 200 }}>
            <InputLabel id="node-status-filter">Status</InputLabel>
            <Select
              labelId="node-status-filter"
              label="Status"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value as StatusFilter)}
            >
              <MenuItem value="all">All</MenuItem>
              <MenuItem value="ready">Ready</MenuItem>
              <MenuItem value="notReady">Not Ready</MenuItem>
              <MenuItem value="schedulingDisabled">Scheduling disabled</MenuItem>
            </Select>
          </FormControl>
        </Stack>

        {nodes.isLoading ? (
          <Box sx={{ display: 'grid', placeItems: 'center', py: 6 }}>
            <CircularProgress />
          </Box>
        ) : (
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Status</TableCell>
                <TableCell>CPU</TableCell>
                <TableCell>Memory</TableCell>
                <TableCell>Disk</TableCell>
                <TableCell>Scheduling</TableCell>
                <TableCell>Version</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {filtered.map((n) => (
                <TableRow
                  key={n.name}
                  hover
                  selected={selectedName === n.name}
                  onClick={() => setSelectedName(n.name)}
                  sx={{ cursor: 'pointer' }}
                >
                  <TableCell>
                    <Typography variant="body2" sx={{ fontWeight: 600 }}>
                      {n.name}
                    </Typography>
                    {n.roles && n.roles.length > 0 && (
                      <Typography variant="caption" color="text.secondary">
                        {n.roles.join(', ')}
                      </Typography>
                    )}
                  </TableCell>
                  <TableCell>
                    <Chip size="small" label={readyLabel(n)} color={readyColor(n)} />
                  </TableCell>
                  <TableCell>{formatPercent(cpuPercent(n))}</TableCell>
                  <TableCell>{formatPercent(memoryPercent(n))}</TableCell>
                  <TableCell>
                    {formatPercent(diskPercent(n)) !== '—'
                      ? formatPercent(diskPercent(n))
                      : n.diskCapacity || n.diskAllocatable || resourceValue(n.capacity, 'ephemeral-storage') !== '—'
                        ? n.diskAllocatable ?? n.diskCapacity ?? resourceValue(n.allocatable ?? n.capacity, 'ephemeral-storage')
                        : '—'}
                  </TableCell>
                  <TableCell>
                    <Chip
                      size="small"
                      variant="outlined"
                      color={isUnschedulable(n) ? 'warning' : 'success'}
                      label={isUnschedulable(n) ? 'Disabled' : 'Schedulable'}
                    />
                  </TableCell>
                  <TableCell>{n.version ?? '—'}</TableCell>
                </TableRow>
              ))}
              {filtered.length === 0 && !nodes.isError && (
                <TableRow>
                  <TableCell colSpan={7}>
                    <Typography color="text.secondary">No nodes match the current filters</Typography>
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        )}
      </Paper>

      <Drawer
        anchor="right"
        open={selectedName != null}
        onClose={() => setSelectedName(null)}
        slotProps={{ paper: { sx: { width: { xs: '100%', sm: 480 }, p: 3 } } }}
      >
        {selectedName && (
          <>
            <Typography variant="h5" gutterBottom>
              {selectedName}
            </Typography>
            <Typography color="text.secondary" sx={{ mb: 2 }}>
              Node details and lifecycle actions
            </Typography>

            {detail.isLoading && !selected && (
              <Box sx={{ display: 'grid', placeItems: 'center', py: 4 }}>
                <CircularProgress size={28} />
              </Box>
            )}
            {detail.isError && !selected && (
              <Alert severity="warning" sx={{ mb: 2 }}>
                Unable to load node details
              </Alert>
            )}

            {selected && (
              <>
                <Stack direction="row" spacing={1} useFlexGap sx={{ mb: 2, flexWrap: 'wrap' }}>
                  <Chip size="small" label={readyLabel(selected)} color={readyColor(selected)} />
                  <Chip
                    size="small"
                    variant="outlined"
                    color={isUnschedulable(selected) ? 'warning' : 'default'}
                    label={isUnschedulable(selected) ? 'Scheduling disabled' : 'Schedulable'}
                  />
                  {selected.version && <Chip size="small" variant="outlined" label={selected.version} />}
                </Stack>

                <Stack direction="row" spacing={1} useFlexGap sx={{ mb: 3, flexWrap: 'wrap' }}>
                  {isUnschedulable(selected) ? (
                    <Button
                      variant="contained"
                      color="secondary"
                      disabled={actionBusy}
                      onClick={() => uncordonMutation.mutate(selected.name)}
                    >
                      Uncordon
                    </Button>
                  ) : (
                    <Button
                      variant="outlined"
                      disabled={actionBusy}
                      onClick={() => cordonMutation.mutate(selected.name)}
                    >
                      Cordon
                    </Button>
                  )}
                  <Button variant="outlined" color="warning" disabled={actionBusy} onClick={openDrain}>
                    Drain
                  </Button>
                  <Button variant="outlined" color="error" disabled={actionBusy} onClick={openReboot}>
                    Reboot
                  </Button>
                </Stack>

                <Typography variant="subtitle1" gutterBottom>
                  Resource usage
                </Typography>
                <UsageBar label="CPU" value={cpuPercent(selected)} />
                <UsageBar label="Memory" value={memoryPercent(selected)} color="secondary" />
                <UsageBar label="Disk" value={diskPercent(selected)} color="warning" />

                <Divider sx={{ my: 2 }} />
                <Typography variant="subtitle1" gutterBottom>
                  Capacity / Allocatable
                </Typography>
                <Table size="small" sx={{ mb: 2 }}>
                  <TableHead>
                    <TableRow>
                      <TableCell>Resource</TableCell>
                      <TableCell>Capacity</TableCell>
                      <TableCell>Allocatable</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    <TableRow>
                      <TableCell>CPU</TableCell>
                      <TableCell>{selected.cpuCapacity ?? resourceValue(selected.capacity, 'cpu')}</TableCell>
                      <TableCell>{selected.cpuAllocatable ?? resourceValue(selected.allocatable, 'cpu')}</TableCell>
                    </TableRow>
                    <TableRow>
                      <TableCell>Memory</TableCell>
                      <TableCell>{selected.memoryCapacity ?? resourceValue(selected.capacity, 'memory')}</TableCell>
                      <TableCell>{selected.memoryAllocatable ?? resourceValue(selected.allocatable, 'memory')}</TableCell>
                    </TableRow>
                    <TableRow>
                      <TableCell>Ephemeral storage</TableCell>
                      <TableCell>
                        {selected.diskCapacity ?? resourceValue(selected.capacity, 'ephemeral-storage')}
                      </TableCell>
                      <TableCell>
                        {selected.diskAllocatable ?? resourceValue(selected.allocatable, 'ephemeral-storage')}
                      </TableCell>
                    </TableRow>
                    <TableRow>
                      <TableCell>Pods</TableCell>
                      <TableCell>{resourceValue(selected.capacity, 'pods')}</TableCell>
                      <TableCell>{resourceValue(selected.allocatable, 'pods')}</TableCell>
                    </TableRow>
                  </TableBody>
                </Table>

                <Typography variant="subtitle1" gutterBottom>
                  Labels
                </Typography>
                <Box sx={{ mb: 2 }}>
                  <KeyValueChips entries={selected.labels} />
                </Box>

                <Typography variant="subtitle1" gutterBottom>
                  Taints
                </Typography>
                <Box sx={{ mb: 2 }}>
                  {(selected.taints ?? []).length === 0 ? (
                    <Typography color="text.secondary">None</Typography>
                  ) : (
                    <Stack spacing={0.5}>
                      {(selected.taints ?? []).map((t, i) => (
                        <Typography key={`${t.key}-${t.effect}-${i}`} variant="body2" sx={{ fontFamily: '"IBM Plex Mono", monospace' }}>
                          {t.key}
                          {t.value ? `=${t.value}` : ''}:{t.effect}
                        </Typography>
                      ))}
                    </Stack>
                  )}
                </Box>

                <Typography variant="subtitle1" gutterBottom>
                  Conditions
                </Typography>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Type</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell>Reason</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(selected.conditions ?? []).map((c) => (
                      <TableRow key={c.type}>
                        <TableCell>{c.type}</TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            label={c.status}
                            color={
                              c.type === 'Ready'
                                ? c.status === 'True'
                                  ? 'success'
                                  : 'error'
                                : c.status === 'True'
                                  ? 'warning'
                                  : 'default'
                            }
                          />
                        </TableCell>
                        <TableCell>
                          <Typography variant="caption">{c.reason || c.message || '—'}</Typography>
                        </TableCell>
                      </TableRow>
                    ))}
                    {(selected.conditions ?? []).length === 0 && (
                      <TableRow>
                        <TableCell colSpan={3}>No conditions reported</TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>

                {(selected.osImage || selected.containerRuntime || selected.kernelVersion) && (
                  <>
                    <Divider sx={{ my: 2 }} />
                    <Typography variant="subtitle1" gutterBottom>
                      System
                    </Typography>
                    <Typography variant="body2">OS: {selected.osImage ?? '—'}</Typography>
                    <Typography variant="body2">Runtime: {selected.containerRuntime ?? '—'}</Typography>
                    <Typography variant="body2">Kernel: {selected.kernelVersion ?? '—'}</Typography>
                    <Typography variant="body2">Arch: {selected.architecture ?? '—'}</Typography>
                  </>
                )}
              </>
            )}
          </>
        )}
      </Drawer>

      <Dialog open={drainOpen} onClose={() => !drainMutation.isPending && setDrainOpen(false)} fullWidth maxWidth="sm">
        <DialogTitle>Drain node</DialogTitle>
        <DialogContent>
          <Alert severity="warning" sx={{ mb: 2 }}>
            Draining <strong>{selectedName}</strong> evicts workloads (DaemonSets ignored). Confirm before continuing.
          </Alert>
          <Stack spacing={1}>
            <FormControlLabel
              control={<Checkbox checked={drainForce} onChange={(e) => setDrainForce(e.target.checked)} />}
              label="Force (ignore unmanaged pods)"
            />
            <FormControlLabel
              control={<Checkbox checked={drainEmptyDir} onChange={(e) => setDrainEmptyDir(e.target.checked)} />}
              label="Delete emptyDir data"
            />
            <TextField
              type="number"
              label="Grace period (seconds)"
              value={drainGrace}
              onChange={(e) => setDrainGrace(Number(e.target.value))}
              slotProps={{ htmlInput: { min: 0 } }}
              size="small"
            />
            <FormControlLabel
              control={<Checkbox checked={drainConfirm} onChange={(e) => setDrainConfirm(e.target.checked)} />}
              label="I understand this will evict pods from the node"
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDrainOpen(false)} disabled={drainMutation.isPending}>
            Cancel
          </Button>
          <Button
            color="warning"
            variant="contained"
            disabled={!drainConfirm || !selectedName || drainMutation.isPending}
            onClick={() =>
              selectedName &&
              drainMutation.mutate({
                name: selectedName,
                options: {
                  force: drainForce,
                  deleteEmptyDirData: drainEmptyDir,
                  gracePeriodSeconds: Number.isFinite(drainGrace) ? drainGrace : 30,
                },
              })
            }
          >
            Drain
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={rebootOpen} onClose={() => !rebootMutation.isPending && setRebootOpen(false)} fullWidth maxWidth="sm">
        <DialogTitle>Reboot node</DialogTitle>
        <DialogContent>
          <Alert severity="error" sx={{ mb: 2 }}>
            Rebooting <strong>{selectedName}</strong> will interrupt all workloads on this machine. This creates a
            privileged reboot pod and cannot be undone from the UI.
          </Alert>
          <Typography variant="body2" sx={{ mb: 1.5 }}>
            Type the node name <strong>{selectedName}</strong> and confirm to proceed.
          </Typography>
          <TextField
            fullWidth
            size="small"
            label="Node name"
            value={rebootTyped}
            onChange={(e) => setRebootTyped(e.target.value)}
            autoComplete="off"
            sx={{ mb: 1.5 }}
          />
          <FormControlLabel
            control={<Checkbox checked={rebootChecked} onChange={(e) => setRebootChecked(e.target.checked)} />}
            label="I explicitly confirm rebooting this node"
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRebootOpen(false)} disabled={rebootMutation.isPending}>
            Cancel
          </Button>
          <Button
            color="error"
            variant="contained"
            disabled={!rebootConfirmed || rebootMutation.isPending}
            onClick={() => selectedName && rebootMutation.mutate(selectedName)}
          >
            Reboot
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar
        open={feedback != null}
        autoHideDuration={5000}
        onClose={() => setFeedback(null)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
      >
        {feedback ? (
          <Alert severity={feedback.severity} onClose={() => setFeedback(null)} variant="filled" sx={{ width: '100%' }}>
            {feedback.message}
          </Alert>
        ) : undefined}
      </Snackbar>
    </Box>
  )
}
