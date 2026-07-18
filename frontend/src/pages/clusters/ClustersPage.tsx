import {
  Alert,
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Paper,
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
import { Link as RouterLink, useNavigate } from 'react-router-dom'
import {
  addManagedCluster,
  getManagedCluster,
  getManagedClusterNamespaces,
  importManagedClusters,
  listManagedClusters,
  removeManagedCluster,
} from '../../api/managedClusters'
import { StatCard } from '../../components/StatCard'
import { useCluster } from '../../context/ClusterContext'
import type { ManagedClusterDetail } from '../../types/clusters'

const EXPLORE_LINKS = [
  { to: '/', label: 'Dashboard' },
  { to: '/nodes', label: 'Nodes' },
  { to: '/namespaces', label: 'Namespaces' },
  { to: '/pods', label: 'Pods' },
  { to: '/deployments', label: 'Deployments' },
  { to: '/services', label: 'Services' },
  { to: '/monitoring', label: 'Monitoring' },
  { to: '/metrics', label: 'Metrics' },
  { to: '/logs', label: 'Logs' },
  { to: '/alerts', label: 'Alerts' },
  { to: '/terminal', label: 'Terminal' },
  { to: '/resources', label: 'Resources' },
] as const

function statusColor(status?: string): 'default' | 'success' | 'warning' | 'error' {
  switch (status) {
    case 'healthy':
      return 'success'
    case 'warning':
      return 'warning'
    case 'critical':
    case 'unreachable':
      return 'error'
    default:
      return 'default'
  }
}

export function ClustersPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const { selectedClusterId, setSelectedClusterId } = useCluster()
  const clusters = useQuery({
    queryKey: ['clusters'],
    queryFn: listManagedClusters,
  })

  const [selectedId, setSelectedId] = useState<number | null>(selectedClusterId)

  const selectCluster = (id: number) => {
    setSelectedId(id)
    setSelectedClusterId(id)
  }

  const openClusterPage = (to: string, id?: number | null) => {
    if (id != null) setSelectedClusterId(id)
    navigate(to)
  }
  const [addOpen, setAddOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [name, setName] = useState('')
  const [context, setContext] = useState('')
  const [kubeconfig, setKubeconfig] = useState('')
  const [importKubeconfig, setImportKubeconfig] = useState('')
  const [namePrefix, setNamePrefix] = useState('')
  const [formError, setFormError] = useState('')

  const detail = useQuery({
    queryKey: ['managed-cluster', selectedId],
    queryFn: () => getManagedCluster(selectedId!),
    enabled: selectedId != null,
    refetchInterval: 20000,
  })

  const namespaces = useQuery({
    queryKey: ['managed-cluster-namespaces', selectedId],
    queryFn: () => getManagedClusterNamespaces(selectedId!),
    enabled: selectedId != null,
  })

  const addMutation = useMutation({
    mutationFn: addManagedCluster,
    onSuccess: (created) => {
      setAddOpen(false)
      setName('')
      setContext('')
      setKubeconfig('')
      setFormError('')
      qc.invalidateQueries({ queryKey: ['clusters'] })
      selectCluster(created.id)
    },
    onError: (e: unknown) => {
      const err = e as { response?: { data?: { error?: string } } }
      setFormError(err?.response?.data?.error ?? 'Failed to add cluster')
    },
  })

  const importMutation = useMutation({
    mutationFn: importManagedClusters,
    onSuccess: (items) => {
      setImportOpen(false)
      setImportKubeconfig('')
      setNamePrefix('')
      setFormError('')
      qc.invalidateQueries({ queryKey: ['clusters'] })
      if (items[0]) selectCluster(items[0].id)
    },
    onError: (e: unknown) => {
      const err = e as { response?: { data?: { error?: string } } }
      setFormError(err?.response?.data?.error ?? 'Failed to import clusters')
    },
  })

  const removeMutation = useMutation({
    mutationFn: removeManagedCluster,
    onSuccess: () => {
      setSelectedId(null)
      setSelectedClusterId(null)
      qc.invalidateQueries({ queryKey: ['clusters'] })
    },
  })

  const selected: ManagedClusterDetail | undefined = detail.data
  const certSummary = useMemo(() => {
    const certs = selected?.certificates ?? []
    if (certs.length === 0) return 'No cert data'
    const soonest = [...certs].sort((a, b) => a.daysLeft - b.daysLeft)[0]
    if (soonest.expired) return 'Expired'
    return `${soonest.daysLeft}d left`
  }, [selected])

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
        <Typography variant="h4">Cluster Management</Typography>
        <Typography color="text.secondary">Module 1 — add, import, health, and namespace browsing</Typography>
      </Box>

      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ mb: 2 }}>
        <Button variant="contained" onClick={() => { setFormError(''); setAddOpen(true) }}>
          Add Cluster
        </Button>
        <Button variant="outlined" onClick={() => { setFormError(''); setImportOpen(true) }}>
          Import Existing Cluster
        </Button>
        <Button
          color="error"
          variant="outlined"
          disabled={selectedId == null || removeMutation.isPending}
          onClick={() => selectedId != null && removeMutation.mutate(selectedId)}
        >
          Remove Cluster
        </Button>
      </Stack>

      {clusters.isError && <Alert severity="error" sx={{ mb: 2 }}>Failed to load clusters</Alert>}

      <Paper sx={{ p: 2, mb: 3 }}>
        <Typography variant="h6" gutterBottom>
          Registered Clusters
        </Typography>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Context</TableCell>
              <TableCell>API Server</TableCell>
              <TableCell>Source</TableCell>
              <TableCell>Status</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {(clusters.data ?? []).map((c) => (
              <TableRow
                key={c.id}
                hover
                selected={selectedId === c.id}
                onClick={() => selectCluster(c.id)}
                sx={{ cursor: 'pointer' }}
              >
                <TableCell>{c.name}</TableCell>
                <TableCell>{c.context}</TableCell>
                <TableCell>{c.server}</TableCell>
                <TableCell>{c.source}</TableCell>
                <TableCell>
                  <Chip size="small" label={c.status || 'unknown'} color={statusColor(c.status)} />
                </TableCell>
              </TableRow>
            ))}
            {(clusters.data ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={5}>No clusters yet — add or import a kubeconfig</TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </Paper>

      {selectedId != null && (
        <>
          {detail.isError && <Alert severity="warning" sx={{ mb: 2 }}>Unable to load cluster details</Alert>}
          {selected && (
            <>
              <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: 'repeat(4, 1fr)' }, mb: 3 }}>
                <StatCard
                  label="Cluster Health"
                  value={selected.health?.overall ?? selected.status}
                  hint={`${selected.health?.message || 'Open dashboard'} · click to open`}
                  accent={
                    selected.health?.overall === 'healthy'
                      ? '#1F8A70'
                      : selected.health?.overall === 'warning'
                        ? '#C9852A'
                        : '#B42318'
                  }
                  onClick={() => openClusterPage('/', selectedId)}
                />
                <StatCard
                  label="Kubernetes Version"
                  value={selected.version?.gitVersion ?? '—'}
                  hint={selected.version ? `${selected.version.platform} · open nodes` : 'Unreachable · open nodes'}
                  onClick={() => openClusterPage('/nodes', selectedId)}
                />
                <StatCard
                  label="API Server Status"
                  value={selected.apiServer?.reachable ? 'Up' : 'Down'}
                  hint={
                    selected.apiServer?.reachable
                      ? `${selected.apiServer.url} · ${selected.apiServer.latencyMs ?? '—'} ms · open monitoring`
                      : `${selected.apiServer?.url || '—'} · open monitoring`
                  }
                  accent={selected.apiServer?.reachable ? '#1F8A70' : '#B42318'}
                  onClick={() => openClusterPage('/monitoring', selectedId)}
                />
                <StatCard
                  label="Certificate Expiry"
                  value={certSummary}
                  hint={(selected.certificates ?? []).map((c) => c.source).join(', ') || 'From kubeconfig · open settings'}
                  accent={(selected.certificates ?? []).some((c) => c.expired || c.daysLeft < 30) ? '#C9852A' : '#1F8A70'}
                  onClick={() => openClusterPage('/settings', selectedId)}
                />
              </Box>

              <Paper sx={{ p: 2, mb: 3 }}>
                <Typography variant="h6" gutterBottom>
                  Explore Cluster
                </Typography>
                <Typography color="text.secondary" sx={{ mb: 1.5 }}>
                  Opens the matching page for the selected cluster.
                </Typography>
                <Stack direction="row" spacing={1} useFlexGap sx={{ flexWrap: 'wrap' }}>
                  {EXPLORE_LINKS.map((link) => (
                    <Button
                      key={link.to}
                      size="small"
                      variant="outlined"
                      component={RouterLink}
                      to={link.to}
                      onClick={() => {
                        if (selectedId != null) setSelectedClusterId(selectedId)
                      }}
                    >
                      {link.label}
                    </Button>
                  ))}
                </Stack>
              </Paper>

              <Paper sx={{ p: 2, mb: 3 }}>
                <Typography variant="h6" gutterBottom>
                  Certificates
                </Typography>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Source</TableCell>
                      <TableCell>Subject</TableCell>
                      <TableCell>Not After</TableCell>
                      <TableCell>Days Left</TableCell>
                      <TableCell>Status</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(selected.certificates ?? []).map((cert, i) => (
                      <TableRow key={i}>
                        <TableCell>{cert.source}</TableCell>
                        <TableCell>{cert.name || cert.subject}</TableCell>
                        <TableCell>{new Date(cert.notAfter).toLocaleString()}</TableCell>
                        <TableCell>{cert.daysLeft}</TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            label={cert.expired ? 'Expired' : cert.daysLeft < 30 ? 'Expiring' : 'Valid'}
                            color={cert.expired ? 'error' : cert.daysLeft < 30 ? 'warning' : 'success'}
                          />
                        </TableCell>
                      </TableRow>
                    ))}
                    {(selected.certificates ?? []).length === 0 && (
                      <TableRow>
                        <TableCell colSpan={5}>No embedded certificates found in kubeconfig</TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>
              </Paper>

              <Paper sx={{ p: 2 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 2, flexWrap: 'wrap', mb: 1 }}>
                  <Typography variant="h6">Namespace Browser</Typography>
                  <Button
                    size="small"
                    variant="outlined"
                    component={RouterLink}
                    to="/namespaces"
                    onClick={() => {
                      if (selectedId != null) setSelectedClusterId(selectedId)
                    }}
                  >
                    Open Namespaces
                  </Button>
                </Box>
                <Typography color="text.secondary" sx={{ mb: 1 }}>
                  Click a namespace to open its pods page.
                </Typography>
                <Divider sx={{ mb: 2 }} />
                {namespaces.isError && <Alert severity="warning">Failed to list namespaces</Alert>}
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Name</TableCell>
                      <TableCell>Status</TableCell>
                      <TableCell align="right">Actions</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(namespaces.data ?? []).map((ns) => (
                      <TableRow
                        key={ns.name}
                        hover
                        sx={{ cursor: 'pointer' }}
                        onClick={() => openClusterPage(`/pods?namespace=${encodeURIComponent(ns.name)}`, selectedId)}
                      >
                        <TableCell>{ns.name}</TableCell>
                        <TableCell>{ns.status ?? '—'}</TableCell>
                        <TableCell align="right" onClick={(e) => e.stopPropagation()}>
                          <Stack direction="row" spacing={1} sx={{ justifyContent: 'flex-end' }}>
                            <Button
                              size="small"
                              component={RouterLink}
                              to={`/pods?namespace=${encodeURIComponent(ns.name)}`}
                              onClick={() => {
                                if (selectedId != null) setSelectedClusterId(selectedId)
                              }}
                            >
                              Pods
                            </Button>
                            <Button
                              size="small"
                              component={RouterLink}
                              to={`/deployments?namespace=${encodeURIComponent(ns.name)}`}
                              onClick={() => {
                                if (selectedId != null) setSelectedClusterId(selectedId)
                              }}
                            >
                              Deployments
                            </Button>
                            <Button
                              size="small"
                              component={RouterLink}
                              to={`/services?namespace=${encodeURIComponent(ns.name)}`}
                              onClick={() => {
                                if (selectedId != null) setSelectedClusterId(selectedId)
                              }}
                            >
                              Services
                            </Button>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    ))}
                    {(namespaces.data ?? []).length === 0 && !namespaces.isError && (
                      <TableRow>
                        <TableCell colSpan={3}>No namespaces</TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>
              </Paper>
            </>
          )}
        </>
      )}

      <Dialog open={addOpen} onClose={() => setAddOpen(false)} fullWidth maxWidth="md">
        <DialogTitle>Add Cluster</DialogTitle>
        <DialogContent>
          {formError && <Alert severity="error" sx={{ mb: 2 }}>{formError}</Alert>}
          <Stack spacing={2} sx={{ mt: 1 }}>
            <TextField label="Cluster Name" value={name} onChange={(e) => setName(e.target.value)} required />
            <TextField label="Context (optional)" value={context} onChange={(e) => setContext(e.target.value)} />
            <TextField
              label="Kubeconfig YAML"
              value={kubeconfig}
              onChange={(e) => setKubeconfig(e.target.value)}
              multiline
              minRows={12}
              required
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAddOpen(false)}>Cancel</Button>
          <Button
            variant="contained"
            disabled={!name || !kubeconfig || addMutation.isPending}
            onClick={() => addMutation.mutate({ name, kubeconfig, context: context || undefined })}
          >
            Add
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog open={importOpen} onClose={() => setImportOpen(false)} fullWidth maxWidth="md">
        <DialogTitle>Import Existing Cluster</DialogTitle>
        <DialogContent>
          {formError && <Alert severity="error" sx={{ mb: 2 }}>{formError}</Alert>}
          <Typography color="text.secondary" sx={{ mb: 2 }}>
            Paste a kubeconfig. Each context is registered as a managed cluster.
          </Typography>
          <Stack spacing={2}>
            <TextField
              label="Name prefix (optional)"
              value={namePrefix}
              onChange={(e) => setNamePrefix(e.target.value)}
              helperText="Clusters named as prefix-context when set"
            />
            <TextField
              label="Kubeconfig YAML"
              value={importKubeconfig}
              onChange={(e) => setImportKubeconfig(e.target.value)}
              multiline
              minRows={12}
              required
            />
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setImportOpen(false)}>Cancel</Button>
          <Button
            variant="contained"
            disabled={!importKubeconfig || importMutation.isPending}
            onClick={() =>
              importMutation.mutate({
                kubeconfig: importKubeconfig,
                namePrefix: namePrefix || undefined,
              })
            }
          >
            Import
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  )
}
