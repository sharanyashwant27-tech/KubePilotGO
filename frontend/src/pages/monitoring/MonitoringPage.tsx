import { Alert, Box, Button, Chip, Paper, Typography } from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { getMonitoringStatus } from '../../api/monitoring'

export default function MonitoringPage() {
  const status = useQuery({ queryKey: ['monitoring-status'], queryFn: getMonitoringStatus, refetchInterval: 30000, retry: false })

  return (
    <Box sx={{ display: 'grid', gap: 2 }}>
      <Typography variant="h5">Monitoring</Typography>
      {status.isError && <Alert severity="warning">Unable to retrieve monitoring health.</Alert>}
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { sm: 'repeat(3, 1fr)' } }}>
        {(status.data ?? []).map((component) => (
          <Paper key={component.name} sx={{ p: 3 }}>
            <Box sx={{ display: 'flex', justifyContent: 'space-between', gap: 1 }}>
              <Typography variant="h6" sx={{ textTransform: 'capitalize' }}>{component.name}</Typography>
              <Chip size="small" label={component.status} color={component.status === 'healthy' ? 'success' : 'warning'} />
            </Box>
            <Typography variant="body2" color="text.secondary" sx={{ my: 1 }}>{component.error ?? `HTTP ${component.statusCode ?? '—'}`}</Typography>
            {component.name === 'grafana' && <Button component="a" href={component.url} target="_blank" rel="noreferrer" size="small">Open Grafana</Button>}
          </Paper>
        ))}
      </Box>
    </Box>
  )
}
