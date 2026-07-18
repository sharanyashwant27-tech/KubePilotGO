import { Box } from '@mui/material'
import { FitAddon } from '@xterm/addon-fit'
import { useEffect, useRef } from 'react'
import { Terminal } from 'xterm'
import 'xterm/css/xterm.css'
import { wsURL } from '../api/client'

type Props = { namespace: string; pod: string; sessionId?: string; onStatus?: (status: 'connecting' | 'connected' | 'disconnected') => void }

export function TerminalView({ namespace, pod, sessionId, onStatus }: Props) {
  const hostRef = useRef<HTMLDivElement>(null)
  const statusRef = useRef(onStatus)
  statusRef.current = onStatus

  useEffect(() => {
    if (!hostRef.current) return
    const term = new Terminal({
      convertEol: true,
      fontFamily: 'IBM Plex Mono, Menlo, monospace',
      fontSize: 13,
      theme: { background: '#0f1720', foreground: '#d7e2ec' },
    })
    const fit = new FitAddon()
    term.loadAddon(fit)
    term.open(hostRef.current)
    fit.fit()

    statusRef.current?.('connecting')
    const id = sessionId ?? `${namespace}-${pod}`
    const url = wsURL(`/ws/namespaces/${namespace}/pods/${pod}/exec?shell=/bin/sh&sessionId=${encodeURIComponent(id)}`)
    const ws = new WebSocket(url)
    ws.binaryType = 'arraybuffer'

    ws.onopen = () => {
      statusRef.current?.('connected')
      ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }))
    }
    ws.onclose = () => statusRef.current?.('disconnected')
    ws.onerror = () => statusRef.current?.('disconnected')
    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') term.write(ev.data)
      else term.write(new Uint8Array(ev.data as ArrayBuffer))
    }
    term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) ws.send(data)
    })
    const onResize = () => {
      fit.fit()
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }))
      }
    }
    window.addEventListener('resize', onResize)

    return () => {
      window.removeEventListener('resize', onResize)
      ws.close()
      term.dispose()
    }
  }, [namespace, pod, sessionId])

  return <Box ref={hostRef} sx={{ height: 420, bgcolor: '#0f1720', borderRadius: 1, p: 1 }} />
}
