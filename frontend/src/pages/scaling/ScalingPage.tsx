import { Alert, Box, Button, Dialog, DialogActions, DialogContent, DialogTitle, Paper, Stack, Table, TableBody, TableCell, TableHead, TableRow, TextField, Typography } from '@mui/material'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { listDeployments, scaleDeployment } from '../../api/deployments'
import { apiErrorMessage, apiErrorStatus } from '../../api/pods'
import { createHPA, deleteHPA, getClusterAutoscalerStatus, listHPA, listVPA, type HPA } from '../../api/scaling'
import { NamespaceSelect } from '../../components/NamespaceSelect'
import { useNamespace } from '../../hooks/useNamespace'

export default function ScalingPage() {
  const { namespace, setNamespace } = useNamespace()
  const qc = useQueryClient()
  const [hpaOpen, setHpaOpen] = useState(false)
  const [scaleOpen, setScaleOpen] = useState(false)
  const [error, setError] = useState('')
  const hpas = useQuery({ queryKey: ['hpa', namespace], queryFn: () => listHPA(namespace), refetchInterval: 15000 })
  const vpas = useQuery({ queryKey: ['vpa', namespace], queryFn: () => listVPA(namespace), retry: false })
  const ca = useQuery({ queryKey: ['cluster-autoscaler'], queryFn: getClusterAutoscalerStatus, retry: false })
  const refresh = () => { qc.invalidateQueries({ queryKey: ['hpa'] }); qc.invalidateQueries({ queryKey: ['vpa'] }) }
  const removeHPA = useMutation({ mutationFn: ({ namespace, name }: HPA) => deleteHPA(namespace, name), onSuccess: refresh, onError: (e) => setError(apiErrorMessage(e)) })
  const addHPA = useMutation({ mutationFn: createHPA, onSuccess: () => { setHpaOpen(false); refresh() }, onError: (e) => setError(apiErrorMessage(e)) })
  const manualScale = useMutation({ mutationFn: ({ name, replicas }: { name: string; replicas: number }) => scaleDeployment(namespace, name, replicas), onSuccess: () => { setScaleOpen(false); qc.invalidateQueries({ queryKey: ['deployments'] }) }, onError: (e) => setError(apiErrorMessage(e)) })
  const vpaUnavailable = vpas.isError && apiErrorStatus(vpas.error) === 503
  return <Box>
    <Box sx={{ mb: 3, py: 2, borderTop: '2px solid #0B3D5C', borderBottom: '2px solid #0B3D5C', textAlign: 'center' }}><Typography variant="h4">Scaling</Typography><Typography color="text.secondary">Manual scaling, horizontal and vertical autoscaling</Typography></Box>
    {error && <Alert severity="error" sx={{ mb: 2 }} onClose={() => setError('')}>{error}</Alert>}
    <Paper sx={{ p: 2, mb: 2 }}><Stack direction={{ xs: 'column', sm: 'row' }} spacing={1} sx={{ justifyContent: 'space-between' }}><NamespaceSelect value={namespace} onChange={setNamespace} /><Stack direction="row" spacing={1}><Button variant="outlined" onClick={() => setScaleOpen(true)}>Manual scale</Button><Button variant="contained" onClick={() => setHpaOpen(true)}>Create HPA</Button></Stack></Stack></Paper>
    <Paper sx={{ p: 2, mb: 2 }}><Typography variant="h6" gutterBottom>Horizontal Pod Autoscalers</Typography><Table size="small"><TableHead><TableRow><TableCell>Name</TableCell><TableCell>Target</TableCell><TableCell>Range</TableCell><TableCell>Current / Desired</TableCell><TableCell /></TableRow></TableHead><TableBody>{(hpas.data ?? []).map((h) => <TableRow key={`${h.namespace}/${h.name}`}><TableCell>{h.name}</TableCell><TableCell>{h.targetKind}/{h.targetName}</TableCell><TableCell>{h.minReplicas ?? 1}–{h.maxReplicas}</TableCell><TableCell>{h.currentReplicas}/{h.desiredReplicas}</TableCell><TableCell><Button color="error" size="small" onClick={() => removeHPA.mutate(h)}>Delete</Button></TableCell></TableRow>)}{(hpas.data ?? []).length === 0 && <TableRow><TableCell colSpan={5}>No HPAs in this namespace</TableCell></TableRow>}</TableBody></Table></Paper>
    <Paper sx={{ p: 2, mb: 2 }}><Typography variant="h6" gutterBottom>Vertical Pod Autoscalers</Typography>{vpaUnavailable ? <Alert severity="info">VPA CRD is not installed on this cluster.</Alert> : vpas.isError ? <Alert severity="warning">{apiErrorMessage(vpas.error, 'VPA information unavailable')}</Alert> : <Table size="small"><TableHead><TableRow><TableCell>Name</TableCell><TableCell>Target</TableCell><TableCell>Mode</TableCell></TableRow></TableHead><TableBody>{(vpas.data ?? []).map((v, i) => { const spec = v.spec as { targetRef?: { kind?: string; name?: string }; updatePolicy?: { updateMode?: string } } | undefined; const metadata = v.metadata as { name?: string } | undefined; return <TableRow key={metadata?.name ?? i}><TableCell>{metadata?.name ?? '—'}</TableCell><TableCell>{spec?.targetRef?.kind}/{spec?.targetRef?.name}</TableCell><TableCell>{spec?.updatePolicy?.updateMode ?? 'Auto'}</TableCell></TableRow> })}{(vpas.data ?? []).length === 0 && <TableRow><TableCell colSpan={3}>No VPAs in this namespace</TableCell></TableRow>}</TableBody></Table>}</Paper>
    <Paper sx={{ p: 2 }}><Typography variant="h6" gutterBottom>Cluster Autoscaler</Typography>{ca.isLoading ? <Typography>Checking availability…</Typography> : ca.data?.available ? <Typography>{ca.data.source === 'deployment' ? `${ca.data.name}: ${ca.data.readyReplicas}/${ca.data.desiredReplicas} ready` : 'Cluster autoscaler status is available via ConfigMap.'}</Typography> : <Alert severity="info">Cluster autoscaler is not available or does not expose status.</Alert>}</Paper>
    <HpaDialog open={hpaOpen} onClose={() => setHpaOpen(false)} busy={addHPA.isPending} onSubmit={(data) => addHPA.mutate({ ...data, namespace })} />
    <ManualScaleDialog open={scaleOpen} onClose={() => setScaleOpen(false)} namespace={namespace} busy={manualScale.isPending} onSubmit={(data) => manualScale.mutate(data)} />
  </Box>
}

function HpaDialog({ open, onClose, onSubmit, busy }: { open: boolean; onClose: () => void; onSubmit: (input: { name: string; targetName: string; minReplicas: number; maxReplicas: number }) => void; busy: boolean }) {
  const [name, setName] = useState(''); const [targetName, setTargetName] = useState(''); const [min, setMin] = useState('1'); const [max, setMax] = useState('3')
  return <Dialog open={open} onClose={onClose}><DialogTitle>Create HPA</DialogTitle><DialogContent><Stack spacing={2} sx={{ pt: 1, minWidth: 320 }}><TextField label="Name" value={name} onChange={(e) => setName(e.target.value)} /><TextField label="Deployment target" value={targetName} onChange={(e) => setTargetName(e.target.value)} /><TextField label="Min replicas" type="number" value={min} onChange={(e) => setMin(e.target.value)} /><TextField label="Max replicas" type="number" value={max} onChange={(e) => setMax(e.target.value)} /></Stack></DialogContent><DialogActions><Button onClick={onClose}>Cancel</Button><Button variant="contained" disabled={busy || !name || !targetName} onClick={() => onSubmit({ name, targetName, minReplicas: Number(min), maxReplicas: Number(max) })}>Create</Button></DialogActions></Dialog>
}
function ManualScaleDialog({ open, onClose, namespace, onSubmit, busy }: { open: boolean; onClose: () => void; namespace: string; onSubmit: (input: { name: string; replicas: number }) => void; busy: boolean }) {
  const deployments = useQuery({ queryKey: ['deployments', namespace], queryFn: () => listDeployments(namespace), enabled: open })
  const [name, setName] = useState(''); const [replicas, setReplicas] = useState('1')
  return <Dialog open={open} onClose={onClose}><DialogTitle>Manual scale</DialogTitle><DialogContent><Stack spacing={2} sx={{ pt: 1, minWidth: 320 }}><TextField label="Deployment" helperText={`Available: ${(deployments.data ?? []).map((d) => d.name).join(', ') || 'none'}`} value={name} onChange={(e) => setName(e.target.value)} /><TextField label="Replicas" type="number" value={replicas} onChange={(e) => setReplicas(e.target.value)} /></Stack></DialogContent><DialogActions><Button onClick={onClose}>Cancel</Button><Button variant="contained" disabled={busy || !name} onClick={() => onSubmit({ name, replicas: Number(replicas) })}>Scale</Button></DialogActions></Dialog>
}
