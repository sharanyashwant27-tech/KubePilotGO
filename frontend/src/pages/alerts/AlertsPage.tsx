import {
  Alert,
  Box,
  Button,
  Chip,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Paper,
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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import {
  acknowledgeAlert,
  deleteAlertChannel,
  fetchAlertChannels,
  fetchAlertHistory,
  fetchAlerts,
  testAlertChannel,
  upsertAlertChannel,
} from '../../api/alerts'

export function AlertsPage() {
  const [tab, setTab] = useState(0)
  const [note, setNote] = useState('')
  const [selectedFingerprint, setSelectedFingerprint] = useState<string | null>(null)
  const [channelName, setChannelName] = useState('slack-default')
  const [channelType, setChannelType] = useState('slack')
  const [channelConfig, setChannelConfig] = useState('{"webhookUrl":""}')
  const qc = useQueryClient()

  const alerts = useQuery({
    queryKey: ['alerts'],
    queryFn: fetchAlerts,
    refetchInterval: 15000,
    retry: false,
  })
  const history = useQuery({
    queryKey: ['alert-history'],
    queryFn: () => fetchAlertHistory(100),
    enabled: tab === 1,
    retry: false,
  })
  const channels = useQuery({
    queryKey: ['alert-channels'],
    queryFn: fetchAlertChannels,
    enabled: tab === 2,
    retry: false,
  })

  const ack = useMutation({
    mutationFn: acknowledgeAlert,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['alerts'] })
      setSelectedFingerprint(null)
      setNote('')
    },
  })
  const saveChannel = useMutation({
    mutationFn: () =>
      upsertAlertChannel({
        name: channelName,
        type: channelType,
        config: channelConfig,
        enabled: true,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['alert-channels'] }),
  })
  const removeChannel = useMutation({
    mutationFn: deleteAlertChannel,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['alert-channels'] }),
  })
  const testChannel = useMutation({
    mutationFn: testAlertChannel,
  })

  const items = alerts.data?.items ?? []
  const acked = alerts.data?.ackedFingerprints ?? {}

  const selected = useMemo(
    () => items.find((a) => (a.fingerprint || `${a.labels?.alertname}|${a.labels?.severity}`) === selectedFingerprint),
    [items, selectedFingerprint],
  )

  return (
    <Paper sx={{ p: 3 }}>
      <Typography variant="h5" gutterBottom>
        Alerts
      </Typography>
      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
        <Tab label="Active" />
        <Tab label="History" />
        <Tab label="Channels" />
      </Tabs>

      {tab === 0 && (
        <>
          {alerts.isError && <Alert severity="warning">AlertManager unavailable</Alert>}
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Alert</TableCell>
                <TableCell>State</TableCell>
                <TableCell>Severity</TableCell>
                <TableCell>Summary</TableCell>
                <TableCell>Ack</TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {items.map((a, i) => {
                const fp = a.fingerprint || `${a.labels?.alertname}|${a.labels?.severity}`
                return (
                  <TableRow key={fp || i}>
                    <TableCell>{a.labels?.alertname ?? '—'}</TableCell>
                    <TableCell>{typeof a.status === 'string' ? a.status : a.status?.state ?? '—'}</TableCell>
                    <TableCell>{a.labels?.severity ?? '—'}</TableCell>
                    <TableCell>{a.annotations?.summary ?? a.annotations?.description ?? '—'}</TableCell>
                    <TableCell>
                      {acked[fp] ? <Chip size="small" color="success" label="acked" /> : <Chip size="small" label="open" />}
                    </TableCell>
                    <TableCell>
                      <Button size="small" disabled={!!acked[fp]} onClick={() => setSelectedFingerprint(fp)}>
                        Acknowledge
                      </Button>
                    </TableCell>
                  </TableRow>
                )
              })}
              {items.length === 0 && !alerts.isError && (
                <TableRow>
                  <TableCell colSpan={6}>No firing alerts</TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </>
      )}

      {tab === 1 && (
        <Table size="small">
          <TableHead>
            <TableRow>
              <TableCell>Alert</TableCell>
              <TableCell>Severity</TableCell>
              <TableCell>State</TableCell>
              <TableCell>Summary</TableCell>
              <TableCell>Seen</TableCell>
            </TableRow>
          </TableHead>
          <TableBody>
            {(history.data ?? []).map((h) => (
              <TableRow key={h.id}>
                <TableCell>{h.alertName || h.fingerprint}</TableCell>
                <TableCell>{h.severity || '—'}</TableCell>
                <TableCell>{h.state || '—'}</TableCell>
                <TableCell>{h.summary || '—'}</TableCell>
                <TableCell>{new Date(h.seenAt).toLocaleString()}</TableCell>
              </TableRow>
            ))}
            {(history.data ?? []).length === 0 && (
              <TableRow>
                <TableCell colSpan={5}>No history yet — open Active alerts to sync.</TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      )}

      {tab === 2 && (
        <Stack spacing={2}>
          <Alert severity="info">
            Channel configs are stored for AlertManager templating (`scripts/render-alertmanager.ps1`). Secrets should come from env vars.
          </Alert>
          <Box sx={{ display: 'flex', gap: 2, flexWrap: 'wrap' }}>
            <TextField size="small" label="Name" value={channelName} onChange={(e) => setChannelName(e.target.value)} />
            <TextField size="small" label="Type" value={channelType} onChange={(e) => setChannelType(e.target.value)} helperText="slack | email | webhook" />
            <TextField size="small" label="Config JSON" value={channelConfig} onChange={(e) => setChannelConfig(e.target.value)} sx={{ minWidth: 320 }} />
            <Button variant="contained" onClick={() => saveChannel.mutate()} disabled={saveChannel.isPending}>
              Save channel
            </Button>
          </Box>
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Type</TableCell>
                <TableCell>Enabled</TableCell>
                <TableCell>Config</TableCell>
                <TableCell />
              </TableRow>
            </TableHead>
            <TableBody>
              {(channels.data ?? []).map((ch) => (
                <TableRow key={ch.id}>
                  <TableCell>{ch.name}</TableCell>
                  <TableCell>{ch.type}</TableCell>
                  <TableCell>{ch.enabled ? 'yes' : 'no'}</TableCell>
                  <TableCell sx={{ maxWidth: 360, overflow: 'hidden', textOverflow: 'ellipsis' }}>{ch.config}</TableCell>
                  <TableCell>
                    {ch.id ? (
                      <Box sx={{ display: 'flex', gap: 1 }}>
                        <Button size="small" onClick={() => testChannel.mutate(ch.id!)}>
                          Test
                        </Button>
                        <Button size="small" color="error" onClick={() => removeChannel.mutate(ch.id!)}>
                          Delete
                        </Button>
                      </Box>
                    ) : null}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Stack>
      )}

      <Dialog open={!!selectedFingerprint} onClose={() => setSelectedFingerprint(null)} fullWidth maxWidth="sm">
        <DialogTitle>Acknowledge alert</DialogTitle>
        <DialogContent>
          <Typography gutterBottom>{selected?.labels?.alertname ?? selectedFingerprint}</Typography>
          <TextField fullWidth multiline minRows={2} label="Note" value={note} onChange={(e) => setNote(e.target.value)} sx={{ mt: 1 }} />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setSelectedFingerprint(null)}>Cancel</Button>
          <Button
            variant="contained"
            disabled={ack.isPending || !selectedFingerprint}
            onClick={() =>
              ack.mutate({
                fingerprint: selectedFingerprint!,
                alertName: selected?.labels?.alertname,
                severity: selected?.labels?.severity,
                note,
                hours: 24,
              })
            }
          >
            Acknowledge
          </Button>
        </DialogActions>
      </Dialog>
    </Paper>
  )
}

export default AlertsPage
