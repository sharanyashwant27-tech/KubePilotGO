import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  MenuItem,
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
import { useState } from 'react'
import { createService, deleteService, listServices, type K8sService } from '../../api/services'
import { NamespaceSelect } from '../../components/NamespaceSelect'
import { useNamespace } from '../../hooks/useNamespace'

export default function ServicesPage() {
  const { namespace, setNamespace } = useNamespace('default')
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const [type, setType] = useState('ClusterIP')
  const [selector, setSelector] = useState('app=demo')
  const [port, setPort] = useState('80')
  const [targetPort, setTargetPort] = useState('8080')
  const qc = useQueryClient()

  const services = useQuery({
    queryKey: ['k8s-services', namespace],
    queryFn: () => listServices(namespace === 'all' ? undefined : namespace),
    retry: false,
  })

  const createMut = useMutation({
    mutationFn: () => {
      const sel: Record<string, string> = {}
      selector.split(',').forEach((part) => {
        const [k, v] = part.split('=').map((s) => s.trim())
        if (k && v) sel[k] = v
      })
      return createService({
        namespace: namespace === 'all' ? 'default' : namespace,
        name,
        type,
        selector: sel,
        ports: [{ name: 'http', port: Number(port), targetPort: Number(targetPort), protocol: 'TCP' }],
      })
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['k8s-services'] })
      setOpen(false)
    },
  })

  const deleteMut = useMutation({
    mutationFn: (svc: K8sService) => deleteService(svc.namespace, svc.name),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['k8s-services'] }),
  })

  return (
    <Stack spacing={2}>
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 2, flexWrap: 'wrap' }}>
        <Typography variant="h5">Services</Typography>
        <Box sx={{ display: 'flex', gap: 1 }}>
          <NamespaceSelect value={namespace} onChange={setNamespace} includeAll />
          <Button variant="contained" onClick={() => setOpen(true)}>
            Create
          </Button>
        </Box>
      </Box>
      {services.isError && <Alert severity="warning">Unable to load services (cluster may be unavailable).</Alert>}
      <Paper>
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Name</TableCell>
              <TableCell>Namespace</TableCell>
              <TableCell>Type</TableCell>
              <TableCell>Cluster IP</TableCell>
              <TableCell>Ports</TableCell>
              <TableCell />
            </TableRow>
          </TableHead>
          <TableBody>
            {(services.data ?? []).map((svc) => (
              <TableRow key={`${svc.namespace}/${svc.name}`}>
                <TableCell>{svc.name}</TableCell>
                <TableCell>{svc.namespace}</TableCell>
                <TableCell>{svc.type}</TableCell>
                <TableCell>{svc.clusterIP || '—'}</TableCell>
                <TableCell>{Array.isArray(svc.ports) ? svc.ports.join(', ') : '—'}</TableCell>
                <TableCell>
                  <Button size="small" color="error" onClick={() => deleteMut.mutate(svc)}>
                    Delete
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {(services.data ?? []).length === 0 && !services.isError && (
              <TableRow>
                <TableCell colSpan={6}>No services</TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </Paper>

      <Dialog open={open} onClose={() => setOpen(false)} fullWidth maxWidth="sm">
        <DialogTitle>Create Service</DialogTitle>
        <DialogContent>
          <Box sx={{ display: 'grid', gap: 2, mt: 1 }}>
            <TextField label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField select label="Type" value={type} onChange={(e) => setType(e.target.value)}>
              {['ClusterIP', 'NodePort', 'LoadBalancer'].map((t) => (
                <MenuItem key={t} value={t}>
                  {t}
                </MenuItem>
              ))}
            </TextField>
            <TextField label="Selector (k=v,k=v)" value={selector} onChange={(e) => setSelector(e.target.value)} />
            <TextField label="Port" value={port} onChange={(e) => setPort(e.target.value)} />
            <TextField label="Target port" value={targetPort} onChange={(e) => setTargetPort(e.target.value)} />
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>Cancel</Button>
          <Button variant="contained" disabled={!name || createMut.isPending} onClick={() => createMut.mutate()}>
            Create
          </Button>
        </DialogActions>
      </Dialog>
    </Stack>
  )
}
