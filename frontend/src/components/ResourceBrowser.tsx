import Editor from '@monaco-editor/react'
import {
  Alert,
  Box,
  Chip,
  CircularProgress,
  Drawer,
  FormControl,
  InputLabel,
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
  IconButton,
} from '@mui/material'
import CloseIcon from '@mui/icons-material/Close'
import { useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { getResource, getResourceYaml, listResources, type ResourceSummary } from '../api/resources'
import { NamespaceSelect } from './NamespaceSelect'

const CLUSTER_SCOPED = new Set(['namespaces', 'persistentvolumes', 'storageclasses'])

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

function summaryExtra(item: ResourceSummary): string {
  if (item.phase) return item.phase
  if (item.status) return String(item.status)
  if (item.type) return item.type
  if (item.clusterIP) return item.clusterIP
  if (item.ready != null || item.replicas != null) return `${item.ready ?? 0}/${item.replicas ?? 0}`
  if (item.storageClass) return item.storageClass
  if (item.keys != null) return `${item.keys} keys`
  if (item.rules != null) return `${item.rules} rules`
  return '—'
}

export type ResourceBrowserProps = {
  title: string
  kinds: string[]
  defaultKind?: string
  allowKindSelect?: boolean
  showNamespace?: boolean
}

export function ResourceBrowser({
  title,
  kinds,
  defaultKind,
  allowKindSelect = false,
  showNamespace = true,
}: ResourceBrowserProps) {
  const [kind, setKind] = useState(defaultKind ?? kinds[0] ?? 'pods')
  const [namespace, setNamespace] = useState('all')
  const [labelSelector, setLabelSelector] = useState('')
  const [selected, setSelected] = useState<ResourceSummary | null>(null)
  const [tab, setTab] = useState(0)

  const clusterScoped = CLUSTER_SCOPED.has(kind)
  const effectiveNs = clusterScoped || namespace === 'all' ? undefined : namespace || undefined

  const listQuery = useQuery({
    queryKey: ['resources', kind, effectiveNs ?? '', labelSelector],
    queryFn: () => listResources({ kind, namespace: effectiveNs, labelSelector: labelSelector || undefined }),
    refetchInterval: 15000,
  })

  const detailQuery = useQuery({
    queryKey: ['resource-item', kind, selected?.namespace, selected?.name],
    queryFn: () =>
      getResource({
        kind,
        namespace: selected?.namespace,
        name: selected!.name,
      }),
    enabled: !!selected,
  })

  const yamlQuery = useQuery({
    queryKey: ['resource-yaml', kind, selected?.namespace, selected?.name],
    queryFn: () =>
      getResourceYaml({
        kind,
        namespace: selected?.namespace,
        name: selected!.name,
      }),
    enabled: !!selected && tab === 1,
  })

  const items = useMemo(() => listQuery.data ?? [], [listQuery.data])

  return (
    <Stack spacing={2}>
      <Typography variant="h5">{title}</Typography>
      <Paper sx={{ p: 2 }}>
        <Stack
          direction={{ xs: 'column', md: 'row' }}
          spacing={2}
          sx={{ alignItems: { md: 'center' } }}
        >
          {allowKindSelect ? (
            <FormControl size="small" sx={{ minWidth: 200 }}>
              <InputLabel>Kind</InputLabel>
              <Select label="Kind" value={kind} onChange={(e) => setKind(e.target.value)}>
                {kinds.map((k) => (
                  <MenuItem key={k} value={k}>
                    {k}
                  </MenuItem>
                ))}
              </Select>
            </FormControl>
          ) : null}
          {showNamespace && !clusterScoped ? (
            <NamespaceSelect value={namespace} onChange={setNamespace} includeAll />
          ) : null}
          <TextField
            size="small"
            label="Label selector"
            value={labelSelector}
            onChange={(e) => setLabelSelector(e.target.value)}
            sx={{ minWidth: 240 }}
          />
          <Chip label={`${items.length} items`} />
        </Stack>
      </Paper>

      {listQuery.isLoading ? (
        <Box sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
          <CircularProgress />
        </Box>
      ) : listQuery.isError ? (
        <Alert severity="warning">{(listQuery.error as Error)?.message || 'Failed to load resources'}</Alert>
      ) : (
        <Paper>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                {!clusterScoped ? <TableCell>Namespace</TableCell> : null}
                <TableCell>Summary</TableCell>
                <TableCell>Age</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {items.map((item) => (
                <TableRow
                  key={`${item.namespace}/${item.name}`}
                  hover
                  sx={{ cursor: 'pointer' }}
                  selected={selected?.name === item.name && selected?.namespace === item.namespace}
                  onClick={() => {
                    setSelected(item)
                    setTab(0)
                  }}
                >
                  <TableCell>{item.name}</TableCell>
                  {!clusterScoped ? <TableCell>{item.namespace || '—'}</TableCell> : null}
                  <TableCell>{summaryExtra(item)}</TableCell>
                  <TableCell>{formatAge(item.createdAt)}</TableCell>
                </TableRow>
              ))}
              {items.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={clusterScoped ? 3 : 4}>
                    <Typography color="text.secondary">No resources found.</Typography>
                  </TableCell>
                </TableRow>
              ) : null}
            </TableBody>
          </Table>
        </Paper>
      )}

      <Drawer
        anchor="right"
        open={!!selected}
        onClose={() => setSelected(null)}
        slotProps={{ paper: { sx: { width: { xs: '100%', md: 560 } } } }}
      >
        {selected ? (
          <Box sx={{ p: 2, height: '100%', display: 'flex', flexDirection: 'column' }}>
            <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center', mb: 1 }}>
              <Typography variant="h6">
                {kind}/{selected.name}
              </Typography>
              <IconButton onClick={() => setSelected(null)}>
                <CloseIcon />
              </IconButton>
            </Stack>
            <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 1 }}>
              <Tab label="JSON" />
              <Tab label="YAML" />
            </Tabs>
            <Box sx={{ flex: 1, minHeight: 0 }}>
              {tab === 0 ? (
                detailQuery.isLoading ? (
                  <CircularProgress />
                ) : (
                  <Editor
                    height="100%"
                    defaultLanguage="json"
                    value={JSON.stringify(detailQuery.data ?? {}, null, 2)}
                    options={{ readOnly: true, minimap: { enabled: false } }}
                  />
                )
              ) : yamlQuery.isLoading ? (
                <CircularProgress />
              ) : (
                <Editor
                  height="100%"
                  defaultLanguage="yaml"
                  value={yamlQuery.data ?? ''}
                  options={{ readOnly: true, minimap: { enabled: false } }}
                />
              )}
            </Box>
          </Box>
        ) : null}
      </Drawer>
    </Stack>
  )
}
