import Editor from '@monaco-editor/react'
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  MenuItem,
  Paper,
  Tab,
  Tabs,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import {
  addFavorite,
  deleteSavedFilter,
  getNotificationSettings,
  listFavorites,
  listSavedFilters,
  removeFavorite,
  saveFilter,
  updateNotificationSettings,
} from '../../api/preferences'
import {
  applyYAML,
  fetchHealth,
  fetchHelmReleases,
  fetchReady,
  fetchResourceYAML,
  rollbackHelmRelease,
  uninstallHelmRelease,
} from '../../api/settings'

export function SettingsPage() {
  const [tab, setTab] = useState(0)
  const qc = useQueryClient()

  const health = useQuery({ queryKey: ['health'], queryFn: fetchHealth })
  const ready = useQuery({ queryKey: ['ready'], queryFn: fetchReady })
  const releases = useQuery({
    queryKey: ['helm-releases'],
    queryFn: fetchHelmReleases,
    retry: false,
  })

  const uninstall = useMutation({
    mutationFn: ({ namespace, name }: { namespace: string; name: string }) => uninstallHelmRelease(namespace, name),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['helm-releases'] }),
  })
  const rollback = useMutation({
    mutationFn: ({ namespace, name }: { namespace: string; name: string }) => rollbackHelmRelease(namespace, name),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['helm-releases'] }),
  })

  const [namespace, setNamespace] = useState('default')
  const [name, setName] = useState('')
  const [kind, setKind] = useState<'deployments' | 'configmaps'>('deployments')
  const [yaml, setYaml] = useState('# Load a Deployment or ConfigMap, edit, then Apply\n')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [favoriteResource, setFavoriteResource] = useState('pods/default')
  const [filterName, setFilterName] = useState('my-filter')
  const [filterValue, setFilterValue] = useState('namespace=default')
  const [notifJSON, setNotifJSON] = useState('{"email":true,"slack":false}')

  const favorites = useQuery({ queryKey: ['favorites'], queryFn: listFavorites, enabled: tab === 3 })
  const filters = useQuery({ queryKey: ['saved-filters'], queryFn: listSavedFilters, enabled: tab === 3 })
  const notif = useQuery({
    queryKey: ['notification-settings'],
    queryFn: getNotificationSettings,
    enabled: tab === 3,
    retry: false,
  })

  const addFav = useMutation({
    mutationFn: () => addFavorite(favoriteResource),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['favorites'] }),
  })
  const delFav = useMutation({
    mutationFn: removeFavorite,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['favorites'] }),
  })
  const addFilter = useMutation({
    mutationFn: () => saveFilter(filterName, filterValue),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['saved-filters'] }),
  })
  const delFilter = useMutation({
    mutationFn: deleteSavedFilter,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['saved-filters'] }),
  })
  const saveNotif = useMutation({
    mutationFn: () => updateNotificationSettings(notifJSON),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notification-settings'] }),
  })

  const load = async () => {
    setError('')
    setMessage('')
    try {
      setYaml(await fetchResourceYAML(namespace, kind, name))
      setMessage('Loaded')
    } catch (e: unknown) {
      const err = e as { response?: { data?: { error?: string } } }
      setError(err?.response?.data?.error ?? 'Failed to load')
    }
  }

  const apply = async (dryRun: boolean) => {
    setError('')
    setMessage('')
    try {
      const data = await applyYAML(yaml, dryRun)
      setMessage(`${data.status}${dryRun ? ' (dry-run)' : ''}: ${data.name}`)
    } catch (e: unknown) {
      const err = e as { response?: { data?: { error?: string } } }
      setError(err?.response?.data?.error ?? 'Apply failed')
    }
  }

  return (
    <Paper sx={{ p: 3 }}>
      <Typography variant="h5" gutterBottom>
        Settings
      </Typography>
      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
        <Tab label="Health" />
        <Tab label="Helm" />
        <Tab label="YAML Editor" />
        <Tab label="Preferences" />
      </Tabs>

      {tab === 0 && (
        <>
          {health.isLoading || ready.isLoading ? (
            <CircularProgress size={28} />
          ) : (
            <>
              <Alert severity={health.isSuccess ? 'success' : 'error'} sx={{ mb: 2 }}>
                /api/health: {JSON.stringify(health.data ?? health.error)}
              </Alert>
              <Alert severity={ready.isSuccess ? 'success' : 'error'}>
                /api/ready: {JSON.stringify(ready.data ?? ready.error)}
              </Alert>
            </>
          )}
        </>
      )}

      {tab === 1 && (
        <>
          {releases.isError && <Alert severity="warning">Helm list failed</Alert>}
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Namespace</TableCell>
                <TableCell>Chart</TableCell>
                <TableCell>Status</TableCell>
                <TableCell>Revision</TableCell>
                <TableCell align="right">Actions</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {(releases.data ?? []).map((r) => (
                <TableRow key={`${r.namespace}/${r.name}`}>
                  <TableCell>{r.name}</TableCell>
                  <TableCell>{r.namespace}</TableCell>
                  <TableCell>{r.chart}</TableCell>
                  <TableCell>{r.status}</TableCell>
                  <TableCell>{r.revision}</TableCell>
                  <TableCell align="right">
                    <Button size="small" onClick={() => rollback.mutate({ namespace: r.namespace, name: r.name })}>
                      Rollback
                    </Button>
                    <Button
                      size="small"
                      color="error"
                      onClick={() => uninstall.mutate({ namespace: r.namespace, name: r.name })}
                    >
                      Uninstall
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </>
      )}

      {tab === 2 && (
        <>
          <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap', mb: 2 }}>
            <TextField size="small" label="Namespace" value={namespace} onChange={(e) => setNamespace(e.target.value)} />
            <TextField size="small" label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField
              size="small"
              label="Kind"
              select
              value={kind}
              onChange={(e) => setKind(e.target.value as 'deployments' | 'configmaps')}
              sx={{ minWidth: 160 }}
            >
              <MenuItem value="deployments">Deployment</MenuItem>
              <MenuItem value="configmaps">ConfigMap</MenuItem>
            </TextField>
            <Button variant="outlined" onClick={load}>
              Load
            </Button>
            <Button variant="outlined" onClick={() => apply(true)}>
              Dry Run
            </Button>
            <Button variant="contained" onClick={() => apply(false)}>
              Apply
            </Button>
          </Box>
          {message && <Alert severity="success" sx={{ mb: 2 }}>{message}</Alert>}
          {error && <Alert severity="error" sx={{ mb: 2 }}>{error}</Alert>}
          <Editor height="520px" language="yaml" value={yaml} onChange={(v) => setYaml(v ?? '')} theme="vs-dark" />
        </>
      )}

      {tab === 3 && (
        <Box sx={{ display: 'grid', gap: 3 }}>
          <Box>
            <Typography variant="h6" gutterBottom>Favorites</Typography>
            <Box sx={{ display: 'flex', gap: 1, mb: 1 }}>
              <TextField size="small" label="Resource" value={favoriteResource} onChange={(e) => setFavoriteResource(e.target.value)} />
              <Button variant="contained" onClick={() => addFav.mutate()}>Add</Button>
            </Box>
            <Table size="small">
              <TableBody>
                {(favorites.data ?? []).map((f) => (
                  <TableRow key={f.id}>
                    <TableCell>{f.resource}</TableCell>
                    <TableCell align="right">
                      <Button size="small" color="error" onClick={() => delFav.mutate(f.id)}>Remove</Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
          <Box>
            <Typography variant="h6" gutterBottom>Saved filters</Typography>
            <Box sx={{ display: 'flex', gap: 1, mb: 1, flexWrap: 'wrap' }}>
              <TextField size="small" label="Name" value={filterName} onChange={(e) => setFilterName(e.target.value)} />
              <TextField size="small" label="Filter" value={filterValue} onChange={(e) => setFilterValue(e.target.value)} sx={{ minWidth: 240 }} />
              <Button variant="contained" onClick={() => addFilter.mutate()}>Save</Button>
            </Box>
            <Table size="small">
              <TableBody>
                {(filters.data ?? []).map((f) => (
                  <TableRow key={f.id}>
                    <TableCell>{f.name}</TableCell>
                    <TableCell>{f.filter}</TableCell>
                    <TableCell align="right">
                      <Button size="small" color="error" onClick={() => delFilter.mutate(f.id)}>Delete</Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Box>
          <Box>
            <Typography variant="h6" gutterBottom>Notification preferences</Typography>
            <TextField
              fullWidth
              multiline
              minRows={3}
              label="Settings JSON"
              value={notif.data?.settings ?? notifJSON}
              onChange={(e) => setNotifJSON(e.target.value)}
              sx={{ mb: 1 }}
            />
            <Button variant="contained" onClick={() => saveNotif.mutate()}>Save preferences</Button>
          </Box>
        </Box>
      )}
    </Paper>
  )
}
