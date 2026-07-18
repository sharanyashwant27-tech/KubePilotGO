import {
  Alert,
  Box,
  CircularProgress,
  Divider,
  LinearProgress,
  List,
  ListItem,
  ListItemText,
  Typography,
} from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { fetchAlerts } from '../../api/alerts'
import { fetchDashboardOverview } from '../../api/dashboard'
import { queryRange } from '../../api/metrics'
import { StatCard } from '../../components/StatCard'

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Box sx={{ mb: 3 }}>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 1.5 }}>
        <Typography variant="h6" sx={{ whiteSpace: 'nowrap' }}>
          {title}
        </Typography>
        <Divider sx={{ flex: 1 }} />
      </Box>
      {children}
    </Box>
  )
}

function formatBytes(n?: number) {
  if (!n || n <= 0) return '0 B'
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(1)} ${units[i]}`
}

export function DashboardPage() {
  const overview = useQuery({
    queryKey: ['dashboard-overview'],
    queryFn: fetchDashboardOverview,
    refetchInterval: 15000,
    retry: false,
  })

  const alerts = useQuery({
    queryKey: ['alerts'],
    queryFn: fetchAlerts,
    refetchInterval: 15000,
    retry: false,
  })

  const liveCpu = useQuery({
    queryKey: ['dashboard-live-cpu'],
    queryFn: () => queryRange('sum(rate(container_cpu_usage_seconds_total[5m])) or vector(0)'),
    refetchInterval: 30000,
    retry: false,
  })

  const liveMem = useQuery({
    queryKey: ['dashboard-live-mem'],
    queryFn: () => queryRange('sum(container_memory_working_set_bytes) or vector(0)'),
    refetchInterval: 30000,
    retry: false,
  })

  if (overview.isLoading) {
    return (
      <Box sx={{ display: 'grid', placeItems: 'center', minHeight: 320 }}>
        <CircularProgress />
      </Box>
    )
  }

  if (overview.isError || !overview.data) {
    return (
      <Alert severity="warning">
        Kubernetes Dashboard unavailable. Mount a valid kubeconfig to load cluster data.
      </Alert>
    )
  }

  const data = overview.data
  const recentAlerts = (alerts.data?.items ?? []).slice(0, 8)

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
        <Typography variant="h4" sx={{ letterSpacing: 0.6 }}>
          {data.title || 'Kubernetes Dashboard'}
        </Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>
          {data.cluster.version} · {data.cluster.platform} · status {data.cluster.status}
        </Typography>
      </Box>

      <Section title="Clusters">
        <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: 'repeat(3, 1fr)' } }}>
          <StatCard
            label="Healthy"
            value={data.health.healthy}
            accent="#1F8A70"
            hint="Ready nodes + running pods · open clusters"
            to="/clusters"
          />
          <StatCard
            label="Warning"
            value={data.health.warning}
            accent="#C9852A"
            hint="Pending pods + recent warnings · open alerts"
            to="/alerts"
          />
          <StatCard
            label="Critical"
            value={data.health.critical}
            accent="#B42318"
            hint="NotReady nodes + failed pods · open alerts"
            to="/alerts"
          />
        </Box>
      </Section>

      <Section title="Nodes">
        <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, 1fr)' } }}>
          <StatCard
            label="CPU"
            value={`${data.nodes.cpu}%`}
            hint={`${data.nodes.cpuRequested ?? 0} / ${data.nodes.cpuCapacity ?? 0} cores req · open metrics`}
            to="/metrics"
          />
          <StatCard
            label="Memory"
            value={`${data.nodes.memory}%`}
            hint={`${formatBytes(data.nodes.memoryRequestedBytes)} requested · open metrics`}
            accent="#1F8A70"
            to="/metrics"
          />
          <StatCard
            label="Pods"
            value={data.nodes.pods}
            hint={`${data.nodes.ready}/${data.nodes.total} nodes ready · open pods`}
            to="/pods"
          />
          <StatCard
            label="Namespaces"
            value={data.nodes.namespaces}
            accent="#345B7A"
            hint="Open namespaces"
            to="/namespaces"
          />
        </Box>
      </Section>

      <Section title="Workloads">
        <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(3, 1fr)', lg: 'repeat(6, 1fr)' } }}>
          <StatCard label="Deployments" value={data.workloads.deployments} hint="Open deployments" to="/deployments" />
          <StatCard
            label="ReplicaSets"
            value={data.workloads.replicaSets}
            accent="#345B7A"
            hint="Open resources"
            to="/resources"
          />
          <StatCard
            label="DaemonSets"
            value={data.workloads.daemonSets}
            accent="#1F8A70"
            hint="Open resources"
            to="/resources"
          />
          <StatCard label="StatefulSets" value={data.workloads.statefulSets} hint="Open resources" to="/resources" />
          <StatCard label="Jobs" value={data.workloads.jobs} accent="#C9852A" hint="Open resources" to="/resources" />
          <StatCard
            label="CronJobs"
            value={data.workloads.cronJobs}
            accent="#5B4B8A"
            hint="Open resources"
            to="/resources"
          />
        </Box>
      </Section>

      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', lg: '1fr 1fr' }, mb: 3 }}>
        <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
          <Typography variant="h6" gutterBottom>
            Recent Alerts
          </Typography>
          <Divider sx={{ mb: 1 }} />
          {alerts.isError && <Alert severity="info">AlertManager unavailable</Alert>}
          {!alerts.isError && recentAlerts.length === 0 && (
            <Typography color="text.secondary">No firing alerts</Typography>
          )}
          <List dense>
            {recentAlerts.map((a, i) => (
              <ListItem key={i} disableGutters>
                <ListItemText
                  primary={a.labels?.alertname ?? 'Alert'}
                  secondary={a.annotations?.summary ?? a.annotations?.description ?? a.labels?.severity ?? '—'}
                />
              </ListItem>
            ))}
          </List>
        </Box>

        <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
          <Typography variant="h6" gutterBottom>
            Recent Events
          </Typography>
          <Divider sx={{ mb: 1 }} />
          <List dense>
            {data.recentEvents.map((e, i) => (
              <ListItem key={i} disableGutters alignItems="flex-start">
                <ListItemText
                  primary={`${e.reason} · ${e.object}`}
                  secondary={`${e.namespace || 'default'} — ${e.message}`}
                />
              </ListItem>
            ))}
            {data.recentEvents.length === 0 && <Typography color="text.secondary">No recent events</Typography>}
          </List>
        </Box>

        <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
          <Typography variant="h6" gutterBottom>
            Recent Logs
          </Typography>
          <Divider sx={{ mb: 1 }} />
          <Box
            sx={{
              fontFamily: '"IBM Plex Mono", monospace',
              fontSize: 12,
              bgcolor: '#0f1720',
              color: '#d7e2ec',
              borderRadius: 1,
              p: 2,
              maxHeight: 260,
              overflow: 'auto',
            }}
          >
            {data.recentLogs.length === 0 && <Typography color="grey.500">No recent pod events</Typography>}
            {data.recentLogs.map((l, i) => (
              <Box key={i} sx={{ mb: 1 }}>
                [{l.reason}] {l.object}: {l.message}
              </Box>
            ))}
          </Box>
        </Box>

        <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
          <Typography variant="h6" gutterBottom>
            Resource Usage
          </Typography>
          <Divider sx={{ mb: 2 }} />
          <Typography variant="body2" sx={{ mb: 0.5 }}>
            CPU requests · {data.resourceUsage.cpuPercent}%
          </Typography>
          <LinearProgress variant="determinate" value={Math.min(data.resourceUsage.cpuPercent, 100)} sx={{ mb: 2, height: 8, borderRadius: 1 }} />
          <Typography variant="body2" sx={{ mb: 0.5 }}>
            Memory requests · {data.resourceUsage.memoryPercent}%
          </Typography>
          <LinearProgress
            color="secondary"
            variant="determinate"
            value={Math.min(data.resourceUsage.memoryPercent, 100)}
            sx={{ mb: 2, height: 8, borderRadius: 1 }}
          />
          <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 1 }}>
            <Typography variant="body2">Running: {data.resourceUsage.podsRunning}</Typography>
            <Typography variant="body2">Pending: {data.resourceUsage.podsPending}</Typography>
            <Typography variant="body2">Failed: {data.resourceUsage.podsFailed}</Typography>
            <Typography variant="body2">Succeeded: {data.resourceUsage.podsSucceeded}</Typography>
          </Box>
        </Box>
      </Box>

      <Section title="Live Metrics">
        <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: '1fr 1fr' } }}>
          <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, height: 280, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
            <Typography variant="subtitle1" gutterBottom>
              CPU
            </Typography>
            <ResponsiveContainer width="100%" height="85%">
              <LineChart data={liveCpu.data ?? []}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="t" hide />
                <YAxis />
                <Tooltip />
                <Line type="monotone" dataKey="v" stroke="#0B3D5C" dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </Box>
          <Box sx={{ p: 2.5, bgcolor: 'background.paper', borderRadius: 2, height: 280, boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)' }}>
            <Typography variant="subtitle1" gutterBottom>
              Memory
            </Typography>
            <ResponsiveContainer width="100%" height="85%">
              <LineChart data={liveMem.data ?? []}>
                <CartesianGrid strokeDasharray="3 3" />
                <XAxis dataKey="t" hide />
                <YAxis />
                <Tooltip />
                <Line type="monotone" dataKey="v" stroke="#1F8A70" dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </Box>
        </Box>
      </Section>
    </Box>
  )
}
