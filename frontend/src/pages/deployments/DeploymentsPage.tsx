import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Drawer,
  IconButton,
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
import CloseIcon from '@mui/icons-material/Close'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import {
  createDeployment,
  deleteDeployment,
  getDeploymentHistory,
  listDeployments,
  restartDeployment,
  rollbackDeployment,
  scaleDeployment,
  updateDeploymentImage,
  type Deployment,
} from '../../api/deployments'
import { apiErrorMessage } from '../../api/pods'
import { NamespaceSelect } from '../../components/NamespaceSelect'
import { useNamespace } from '../../hooks/useNamespace'

export function DeploymentsPage() {
  const { namespace, setNamespace } = useNamespace()
  const qc = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)
  const [selected, setSelected] = useState<Deployment | null>(null)
  const [action, setAction] = useState<'scale' | 'image' | 'rollback' | 'delete' | null>(null)
  const [value, setValue] = useState('')
  const [error, setError] = useState('')
  const deployments = useQuery({
    queryKey: ['deployments', namespace],
    queryFn: () => listDeployments(namespace),
    refetchInterval: 15000,
  })
  const history = useQuery({
    queryKey: ['deployment-history', selected?.namespace, selected?.name],
    queryFn: () => getDeploymentHistory(selected!.namespace, selected!.name),
    enabled: selected != null,
  })
  const refresh = () => qc.invalidateQueries({ queryKey: ['deployments'] })
  const mutation = useMutation({
    mutationFn: async (input: { kind: string; deployment: Deployment; value?: string }) => {
      const { kind, deployment: d, value: v } = input
      if (kind === 'restart') return restartDeployment(d.namespace, d.name)
      if (kind === 'scale') return scaleDeployment(d.namespace, d.name, Number(v))
      if (kind === 'image') return updateDeploymentImage(d.namespace, d.name, v || '')
      if (kind === 'rollback') return rollbackDeployment(d.namespace, d.name, v || '')
      return deleteDeployment(d.namespace, d.name)
    },
    onSuccess: () => { setAction(null); setError(''); refresh() },
    onError: (e) => setError(apiErrorMessage(e, 'Deployment action failed')),
  })
  const create = useMutation({
    mutationFn: createDeployment,
    onSuccess: () => { setCreateOpen(false); setError(''); refresh() },
    onError: (e) => setError(apiErrorMessage(e, 'Failed to create deployment')),
  })
  const run = (kind: 'restart' | 'scale' | 'image' | 'rollback' | 'delete', d: Deployment) => {
    setError('')
    if (kind === 'restart') mutation.mutate({ kind, deployment: d })
    else { setSelected(d); setValue(kind === 'scale' ? String(d.desired) : ''); setAction(kind) }
  }

  return (
    <Box>
      <Box sx={{ mb: 3, py: 2, borderTop: '2px solid #0B3D5C', borderBottom: '2px solid #0B3D5C', textAlign: 'center' }}>
        <Typography variant="h4">Deployments</Typography>
        <Typography color="text.secondary">Create, update, scale, roll out, and inspect workloads</Typography>
      </Box>
      {error && <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError('')}>{error}</Alert>}
      <Paper sx={{ p: 2, mb: 2 }}>
        <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ justifyContent: 'space-between' }}>
          <NamespaceSelect value={namespace} onChange={setNamespace} />
          <Button variant="contained" onClick={() => { setError(''); setCreateOpen(true) }}>Create deployment</Button>
        </Stack>
      </Paper>
      <Paper sx={{ p: 2 }}>
        <Table size="small">
          <TableHead><TableRow><TableCell>Name</TableCell><TableCell>Image</TableCell><TableCell>Ready</TableCell><TableCell>Desired</TableCell><TableCell>Available</TableCell><TableCell align="right">Actions</TableCell></TableRow></TableHead>
          <TableBody>
            {(deployments.data ?? []).map((d) => (
              <TableRow key={`${d.namespace}/${d.name}`} hover onClick={() => setSelected(d)} sx={{ cursor: 'pointer' }}>
                <TableCell>{d.name}</TableCell><TableCell sx={{ maxWidth: 220, overflow: 'hidden', textOverflow: 'ellipsis' }}>{d.image}</TableCell><TableCell>{d.ready}</TableCell><TableCell>{d.desired}</TableCell><TableCell>{d.available}</TableCell>
                <TableCell align="right" onClick={(e) => e.stopPropagation()}>
                  <Button size="small" onClick={() => run('scale', d)}>Scale</Button>
                  <Button size="small" onClick={() => run('restart', d)}>Restart</Button>
                  <Button size="small" color="error" onClick={() => run('delete', d)}>Delete</Button>
                </TableCell>
              </TableRow>
            ))}
            {(deployments.data ?? []).length === 0 && <TableRow><TableCell colSpan={6}>No deployments found</TableCell></TableRow>}
          </TableBody>
        </Table>
      </Paper>

      <Drawer anchor="right" open={selected != null} onClose={() => setSelected(null)} slotProps={{ paper: { sx: { width: { xs: '100%', sm: 500 }, p: 2 } } }}>
        {selected && <><Box sx={{ display: 'flex', justifyContent: 'space-between' }}><Box><Typography variant="h6">{selected.name}</Typography><Typography color="text.secondary">{selected.namespace}</Typography></Box><IconButton onClick={() => setSelected(null)}><CloseIcon /></IconButton></Box>
          <Stack direction="row" spacing={1} sx={{ my: 2, flexWrap: 'wrap' }} useFlexGap>
            <Button variant="outlined" onClick={() => run('scale', selected)}>Scale</Button><Button variant="outlined" onClick={() => run('restart', selected)}>Restart</Button><Button variant="outlined" onClick={() => run('image', selected)}>Update image</Button><Button variant="outlined" onClick={() => run('rollback', selected)}>Rollback</Button>
          </Stack>
          <Typography variant="subtitle1" gutterBottom>ReplicaSet history</Typography>
          {history.isLoading ? <Typography>Loading…</Typography> : <Table size="small"><TableHead><TableRow><TableCell>Revision</TableCell><TableCell>ReplicaSet</TableCell><TableCell>Ready</TableCell></TableRow></TableHead><TableBody>{(history.data ?? []).map((h) => <TableRow key={h.name}><TableCell>{h.revision}</TableCell><TableCell>{h.name}</TableCell><TableCell>{h.ready}/{h.replicas}</TableCell></TableRow>)}</TableBody></Table>}
        </>}
      </Drawer>

      <DeploymentDialog open={createOpen} title="Create deployment" submitLabel="Create" onClose={() => setCreateOpen(false)} onSubmit={(data) => create.mutate({ ...data, namespace })} busy={create.isPending} />
      <Dialog open={action != null} onClose={() => !mutation.isPending && setAction(null)}><DialogTitle>{action === 'delete' ? 'Delete deployment?' : `${action === 'image' ? 'Update image' : action === 'rollback' ? 'Rollback revision' : 'Scale replicas'}`}</DialogTitle><DialogContent><TextField autoFocus fullWidth sx={{ mt: 1 }} label={action === 'scale' ? 'Replicas' : action === 'image' ? 'Image' : action === 'rollback' ? 'Revision' : 'Confirm deletion'} value={value} onChange={(e) => setValue(e.target.value)} type={action === 'scale' ? 'number' : 'text'} /></DialogContent><DialogActions><Button onClick={() => setAction(null)}>Cancel</Button><Button variant="contained" color={action === 'delete' ? 'error' : 'primary'} disabled={mutation.isPending || (action === 'delete' && value !== selected?.name)} onClick={() => selected && mutation.mutate({ kind: action!, deployment: selected, value })}>{mutation.isPending ? 'Working…' : 'Confirm'}</Button></DialogActions></Dialog>
    </Box>
  )
}

function DeploymentDialog({ open, title, submitLabel, onClose, onSubmit, busy }: { open: boolean; title: string; submitLabel: string; onClose: () => void; onSubmit: (data: { name: string; image: string; replicas: number }) => void; busy: boolean }) {
  const [name, setName] = useState(''); const [image, setImage] = useState(''); const [replicas, setReplicas] = useState('1')
  return <Dialog open={open} onClose={onClose}><DialogTitle>{title}</DialogTitle><DialogContent><Stack spacing={2} sx={{ pt: 1, minWidth: 320 }}><TextField autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} /><TextField label="Image" placeholder="nginx:latest" value={image} onChange={(e) => setImage(e.target.value)} /><TextField label="Replicas" type="number" value={replicas} onChange={(e) => setReplicas(e.target.value)} /></Stack></DialogContent><DialogActions><Button onClick={onClose}>Cancel</Button><Button variant="contained" disabled={busy || !name || !image} onClick={() => onSubmit({ name, image, replicas: Number(replicas) })}>{busy ? 'Creating…' : submitLabel}</Button></DialogActions></Dialog>
}
