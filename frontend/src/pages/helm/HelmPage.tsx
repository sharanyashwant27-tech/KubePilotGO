import { Alert, Box, Button, Divider, Paper, Stack, TextField, Typography } from '@mui/material'
import { useEffect, useState } from 'react'
import { addRepo, fetchReleases, fetchRepos, installRelease, releaseHistory, releaseValues, removeRepo, rollbackRelease, searchCharts, uninstallRelease, upgradeRelease, type Chart, type HelmRelease, type HelmRepository } from '../../api/helm'

export default function HelmPage() {
  const [namespace, setNamespace] = useState('default')
  const [releases, setReleases] = useState<HelmRelease[]>([])
  const [repos, setRepos] = useState<HelmRepository[]>([])
  const [charts, setCharts] = useState<Chart[]>([])
  const [name, setName] = useState('')
  const [chart, setChart] = useState('')
  const [version, setVersion] = useState('')
  const [values, setValues] = useState('{}')
  const [query, setQuery] = useState('')
  const [message, setMessage] = useState('')
  const refresh = async () => {
    try { const [r, p] = await Promise.all([fetchReleases(namespace), fetchRepos()]); setReleases(r); setRepos(p) } catch (e) { setMessage(e instanceof Error ? e.message : String(e)) }
  }
  useEffect(() => { void refresh() }, [namespace])
  const perform = async (operation: () => Promise<unknown>) => { try { setMessage(JSON.stringify(await operation(), null, 2)); await refresh() } catch (e) { setMessage(e instanceof Error ? e.message : String(e)) } }
  const deploy = (upgrade = false) => perform(() => upgrade ? upgradeRelease(namespace, name, { name, chart, version, values }) : installRelease(namespace, { name, chart, version, values }))
  return <Paper sx={{ p: 3 }}>
    <Typography variant="h5" gutterBottom>Helm</Typography>
    <Stack direction="row" spacing={1} sx={{ mb: 2 }}><TextField size="small" label="Namespace" value={namespace} onChange={(e) => setNamespace(e.target.value)} /><Button onClick={() => void refresh()}>Refresh</Button></Stack>
    <Typography variant="h6">Install or upgrade</Typography>
    <Stack direction="row" spacing={1} sx={{ my: 1, flexWrap: 'wrap' }}>
      <TextField size="small" label="Release" value={name} onChange={(e) => setName(e.target.value)} />
      <TextField size="small" label="Chart (repo/chart)" value={chart} onChange={(e) => setChart(e.target.value)} />
      <TextField size="small" label="Version" value={version} onChange={(e) => setVersion(e.target.value)} />
      <Button variant="contained" disabled={!name || !chart} onClick={() => void deploy()}>Install</Button>
      <Button disabled={!name || !chart} onClick={() => void deploy(true)}>Upgrade</Button>
    </Stack>
    <TextField multiline fullWidth minRows={4} label="Values YAML" value={values} onChange={(e) => setValues(e.target.value)} />
    <Divider sx={{ my: 2 }} />
    <Typography variant="h6">Releases</Typography>
    {releases.map((release) => <Stack key={`${release.namespace}/${release.name}`} direction="row" spacing={1} sx={{ py: .5, flexWrap: 'wrap', alignItems: 'center' }}>
      <Typography sx={{ minWidth: 300 }}>{release.name} · {release.chart} · {release.status}</Typography>
      <Button size="small" onClick={() => void perform(() => releaseHistory(release.namespace, release.name))}>History</Button>
      <Button size="small" onClick={() => void perform(async () => JSON.stringify(await releaseValues(release.namespace, release.name), null, 2))}>Values</Button>
      <Button size="small" onClick={() => { const revision = Number(window.prompt('Revision to roll back to:')); if (revision) void perform(() => rollbackRelease(release.namespace, release.name, revision)) }}>Rollback</Button>
      <Button size="small" color="error" onClick={() => void perform(() => uninstallRelease(release.namespace, release.name))}>Delete</Button>
    </Stack>)}
    <Divider sx={{ my: 2 }} />
    <Typography variant="h6">Repositories and chart search</Typography>
    <Stack direction="row" spacing={1} sx={{ my: 1, flexWrap: 'wrap' }}>
      <Button onClick={() => { const repoName = window.prompt('Repository name:'); const url = window.prompt('Repository URL:'); if (repoName && url) void perform(() => addRepo({ name: repoName, url })) }}>Add repo</Button>
      <TextField size="small" label="Search charts" value={query} onChange={(e) => setQuery(e.target.value)} />
      <Button onClick={() => void perform(async () => { const results = await searchCharts(query); setCharts(results); return { charts: results.length } })}>Search</Button>
    </Stack>
    {repos.map((repo) => <Stack key={repo.name} direction="row" spacing={1}><Typography>{repo.name}: {repo.url}</Typography><Button size="small" color="error" onClick={() => void perform(() => removeRepo(repo.name))}>Remove</Button></Stack>)}
    {charts.map((item) => <Typography key={`${item.repository}/${item.name}`}>{item.repository}/{item.name} · {item.version} — {item.description}</Typography>)}
    {message && <Alert sx={{ mt: 2 }}><Box component="pre" sx={{ m: 0, whiteSpace: 'pre-wrap' }}>{message}</Box></Alert>}
  </Paper>
}
