import { Box, Button, Chip, MenuItem, Paper, Tab, Tabs, TextField, Typography } from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { fetchPods } from '../../api/cluster'
import { NamespaceSelect } from '../../components/NamespaceSelect'
import { TerminalView } from '../../components/TerminalView'
import { useNamespace } from '../../hooks/useNamespace'

export function TerminalPage() {
  const [params] = useSearchParams()
  const initialNs = params.get('ns') ?? 'default'
  const initialPod = params.get('pod') ?? ''
  const { namespace, setNamespace } = useNamespace(initialNs)
  const [pod, setPod] = useState(initialPod)
  const [sessions, setSessions] = useState<Array<{ id: string; namespace: string; pod: string; status: 'connecting' | 'connected' | 'disconnected' }>>([])
  const [activeSession, setActiveSession] = useState(0)

  const pods = useQuery({
    queryKey: ['pods', namespace],
    queryFn: () => fetchPods(namespace),
  })

  const podOptions = useMemo(() => (pods.data ?? []).map((p) => p.name), [pods.data])
  const openSession = () => {
    if (!pod) return
    const id = globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random()}`
    setSessions((current) => [...current, { id, namespace, pod, status: 'connecting' }])
    setActiveSession(sessions.length)
  }
  const setStatus = (id: string, status: 'connecting' | 'connected' | 'disconnected') =>
    setSessions((current) => current.map((session) => session.id === id ? { ...session, status } : session))

  return (
    <Paper sx={{ p: 3 }}>
      <Typography variant="h5" gutterBottom>
        Terminal
      </Typography>
      <Box sx={{ display: 'flex', gap: 2, mb: 2, flexWrap: 'wrap' }}>
        <NamespaceSelect value={namespace} onChange={(ns) => { setNamespace(ns); setPod('') }} />
        <TextField
          select
          size="small"
          label="Pod"
          value={pod}
          onChange={(e) => setPod(e.target.value)}
          sx={{ minWidth: 240 }}
        >
          {podOptions.map((name) => (
            <MenuItem key={name} value={name}>
              {name}
            </MenuItem>
          ))}
        </TextField>
      </Box>
      {pod && <Button variant="contained" onClick={openSession} sx={{ mb: 2 }}>Open session</Button>}
      {sessions.length > 0 ? (
        <>
          <Tabs value={activeSession} onChange={(_, value) => setActiveSession(value)} variant="scrollable">
            {sessions.map((session, index) => <Tab key={session.id} value={index} label={`${session.pod} ${index + 1} · ${session.status}`} />)}
          </Tabs>
          {sessions.map((session, index) => index === activeSession && <Box key={session.id}>
            <Chip size="small" label={session.status} color={session.status === 'connected' ? 'success' : session.status === 'connecting' ? 'warning' : 'default'} sx={{ my: 1 }} />
            <TerminalView namespace={session.namespace} pod={session.pod} sessionId={session.id} onStatus={(status) => setStatus(session.id, status)} />
          </Box>)}
        </>
      ) : (
        <Typography color="text.secondary">{pod ? 'Open a session to start a shell' : 'Select a pod to open a shell'}</Typography>
      )}
    </Paper>
  )
}
