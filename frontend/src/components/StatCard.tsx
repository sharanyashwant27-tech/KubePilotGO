import { Box, Typography } from '@mui/material'
import type { ReactNode } from 'react'
import { Link as RouterLink } from 'react-router-dom'

type Props = {
  label: string
  value: ReactNode
  hint?: string
  accent?: string
  /** When set, the card navigates to this path on click. */
  to?: string
  onClick?: () => void
}

export function StatCard({ label, value, hint, accent = '#0B3D5C', to, onClick }: Props) {
  const interactive = Boolean(to || onClick)
  const linkProps = to
    ? { component: RouterLink, to, onClick }
    : onClick
      ? { component: 'button' as const, type: 'button' as const, onClick }
      : {}

  return (
    <Box
      {...linkProps}
      sx={{
        p: 2.5,
        borderRadius: 2,
        bgcolor: 'background.paper',
        borderTop: `3px solid ${accent}`,
        boxShadow: '0 1px 2px rgba(11, 61, 92, 0.08)',
        minHeight: 110,
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        textAlign: 'left',
        textDecoration: 'none',
        color: 'inherit',
        width: '100%',
        border: 'none',
        cursor: interactive ? 'pointer' : 'default',
        transition: 'box-shadow 0.15s ease, transform 0.15s ease',
        ...(interactive
          ? {
              '&:hover': {
                boxShadow: '0 4px 12px rgba(11, 61, 92, 0.16)',
                transform: 'translateY(-1px)',
              },
            }
          : {}),
      }}
    >
      <Typography variant="body2" color="text.secondary" sx={{ letterSpacing: 0.4, textTransform: 'uppercase', fontSize: 12 }}>
        {label}
      </Typography>
      <Typography variant="h4" sx={{ my: 1, color: accent, fontWeight: 650 }}>
        {value}
      </Typography>
      {hint && (
        <Typography variant="caption" color="text.secondary">
          {hint}
        </Typography>
      )}
    </Box>
  )
}
