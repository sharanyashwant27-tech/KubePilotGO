import { Alert, Box, Button, Paper, Stack, TextField, Typography } from '@mui/material'
import { useState } from 'react'
import { applyYAML, diffYAML, fetchYAML, validateYAML } from '../../api/yaml'

export default function YamlPage() {
  const [yaml, setYaml] = useState('apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: example\n  namespace: default\ndata: {}\n')
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(false)
  const request = async (operation: () => Promise<unknown>) => {
    setLoading(true)
    try { setMessage(JSON.stringify(await operation(), null, 2)) } catch (error) { setMessage(error instanceof Error ? error.message : String(error)) } finally { setLoading(false) }
  }
  const load = () => {
    const kind = window.prompt('Kind (for example ConfigMap):')
    const namespace = window.prompt('Namespace:', 'default')
    const name = window.prompt('Resource name:')
    if (kind && namespace && name) request(async () => { const content = await fetchYAML(kind, namespace, name); setYaml(content); return { loaded: `${kind}/${name}` } })
  }
  return <Paper sx={{ p: 3 }}>
    <Typography variant="h5" gutterBottom>YAML editor</Typography>
    <Stack direction="row" spacing={1} sx={{ mb: 2, flexWrap: 'wrap' }}>
      <Button onClick={load}>Load</Button>
      <Button onClick={() => request(() => validateYAML({ yaml }))} disabled={loading}>Validate</Button>
      <Button variant="contained" onClick={() => request(() => applyYAML({ yaml }))} disabled={loading}>Apply</Button>
      <Button onClick={() => request(() => diffYAML({ yaml }))} disabled={loading}>Diff</Button>
    </Stack>
    <TextField multiline fullWidth minRows={22} value={yaml} onChange={(event) => setYaml(event.target.value)} />
    {message && <Alert severity={message.includes('"error"') ? 'error' : 'info'} sx={{ mt: 2 }}><Box component="pre" sx={{ m: 0, whiteSpace: 'pre-wrap' }}>{message}</Box></Alert>}
  </Paper>
}
