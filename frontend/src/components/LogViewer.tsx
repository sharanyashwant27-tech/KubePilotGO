import { Box, Typography } from '@mui/material'
import { useEffect, useRef, useState } from 'react'
import { wsURL } from '../api/client'

type Props = { namespace: string; pod: string; container?: string; regex?: string }

export function LogViewer({ namespace, pod, container, regex }: Props) {
  const [lines, setLines] = useState<string[]>([])
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const query = new URLSearchParams({ follow: 'true', tail: '200' })
    if (container) query.set('container', container)
    const url = wsURL(`/ws/namespaces/${namespace}/pods/${pod}/logs?${query}`)
    const ws = new WebSocket(url)
    ws.onmessage = (ev) => {
      const text = typeof ev.data === 'string' ? ev.data : ''
      setLines((prev) => [...prev.slice(-500), ...text.split('\n').filter(Boolean)])
    }
    return () => ws.close()
  }, [namespace, pod, container])

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [lines])

  return (
    <Box
      sx={{
        bgcolor: '#0f1720',
        color: '#d7e2ec',
        fontFamily: '"IBM Plex Mono", monospace',
        fontSize: 13,
        p: 2,
        height: 420,
        overflow: 'auto',
        borderRadius: 1,
      }}
    >
      {lines.length === 0 && <Typography color="grey.500">Waiting for logs…</Typography>}
      {lines.filter((line) => {
        if (!regex) return true
        try { return new RegExp(regex).test(line) } catch { return true }
      }).map((line, i) => (
        <Box key={i} component="div">
          {line}
        </Box>
      ))}
      <div ref={bottomRef} />
    </Box>
  )
}
