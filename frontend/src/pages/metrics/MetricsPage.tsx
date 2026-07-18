import { Alert, Box, MenuItem, Paper, TextField, Typography } from '@mui/material'
import { useQueries, useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { getMetricPresets, queryRange } from '../../api/metrics'

export function MetricsPage() {
  const [presetID, setPresetID] = useState('cpu')
  const [refreshSeconds, setRefreshSeconds] = useState(30)
  const presets = useQuery({ queryKey: ['metric-presets'], queryFn: getMetricPresets, retry: false })
  const selected = useMemo(() => presets.data?.find((item) => item.id === presetID) ?? presets.data?.[0], [presetID, presets.data])
  const secondary = useMemo(
    () => presets.data?.find((item) => item.id === (presetID === 'memory' ? 'cpu' : 'memory')),
    [presetID, presets.data],
  )
  const charts = useQueries({
    queries: [selected, secondary].filter(Boolean).map((preset) => ({
      queryKey: ['metric-range', preset!.id, refreshSeconds],
      queryFn: () => queryRange(preset!.query),
      refetchInterval: refreshSeconds * 1000,
      retry: false,
    })),
  })
  const values = charts[0]?.data ?? []
  const max = Math.max(...values.map((item) => item.v), 1)

  return (
    <Box sx={{ display: 'grid', gap: 2 }}>
      <Typography variant="h5">Metrics</Typography>
      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 2 }}>
        <TextField select label="Metric preset" size="small" value={selected?.id ?? presetID} onChange={(e) => setPresetID(e.target.value)} sx={{ minWidth: 220 }}>
          {(presets.data ?? []).map((preset) => <MenuItem key={preset.id} value={preset.id}>{preset.name}</MenuItem>)}
        </TextField>
        <TextField select label="Live refresh" size="small" value={refreshSeconds} onChange={(e) => setRefreshSeconds(Number(e.target.value))} sx={{ minWidth: 160 }}>
          {[10, 30, 60].map((seconds) => <MenuItem key={seconds} value={seconds}>{seconds} seconds</MenuItem>)}
        </TextField>
      </Box>
      {(presets.isError || charts.some((chart) => chart.isError)) && (
        <Alert severity="info">
          Prometheus may not have cluster metrics yet. Charts show when data is available.
        </Alert>
      )}
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { md: '1fr 1fr' } }}>
        {[selected, secondary].map((preset, index) => preset && (
          <Paper key={preset.id} sx={{ p: 3, height: 320 }}>
            <Typography variant="h6">{preset.name} <Typography component="span" color="text.secondary">({preset.unit})</Typography></Typography>
            <ResponsiveContainer width="100%" height="85%">
              <LineChart data={charts[index]?.data ?? []}>
                <CartesianGrid strokeDasharray="3 3" /><XAxis dataKey="t" hide /><YAxis /><Tooltip />
                <Line type="monotone" dataKey="v" stroke={index ? '#1F8A70' : '#0B3D5C'} dot={false} />
              </LineChart>
            </ResponsiveContainer>
          </Paper>
        ))}
      </Box>
      <Paper sx={{ p: 3 }}>
        <Typography variant="h6" gutterBottom>{selected?.name ?? 'Metric'} activity</Typography>
        <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(20, 1fr)', gap: 0.5 }}>
          {values.slice(-60).map((point, index) => (
            <Box key={`${point.t}-${index}`} title={`${point.t}: ${point.v}`} sx={{ aspectRatio: '1', borderRadius: 0.5, bgcolor: `rgba(11, 61, 92, ${0.15 + 0.85 * (point.v / max)})` }} />
          ))}
        </Box>
      </Paper>
    </Box>
  )
}
