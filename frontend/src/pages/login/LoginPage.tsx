import { Alert, Box, Button, CircularProgress, Divider, Paper, TextField, Typography } from '@mui/material'
import { useEffect, useState, type FormEvent } from 'react'
import { Navigate, useSearchParams } from 'react-router-dom'
import { api } from '../../api/client'
import { useAuth } from '../../hooks/useAuth'

export function LoginPage() {
  const { user, login, completeOIDCLogin, loading } = useAuth()
  const [params] = useSearchParams()
  const [username, setUsername] = useState('admin')
  const [password, setPassword] = useState('admin123')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [oidcConfigured, setOidcConfigured] = useState(false)
  const [oidcBusy, setOidcBusy] = useState(false)

  useEffect(() => {
    api
      .get<{ configured: boolean }>('/auth/oidc/status')
      .then((res) => setOidcConfigured(!!res.data.configured))
      .catch(() => setOidcConfigured(false))
  }, [])

  useEffect(() => {
    if (params.get('oidc_error')) {
      setError('OIDC authentication failed')
    }
  }, [params])

  useEffect(() => {
    const hash = window.location.hash.replace(/^#/, '')
    if (!hash) return
    const values = new URLSearchParams(hash)
    const accessToken = values.get('accessToken')
    const refreshToken = values.get('refreshToken')
    if (!accessToken || !refreshToken) return
    setOidcBusy(true)
    void completeOIDCLogin(accessToken, refreshToken)
      .then(() => {
        window.history.replaceState(null, '', '/login')
      })
      .catch(() => setError('OIDC session could not be established'))
      .finally(() => setOidcBusy(false))
  }, [completeOIDCLogin])

  if (!loading && user) return <Navigate to="/" replace />
  if (loading || oidcBusy) {
    return (
      <Box sx={{ minHeight: '100vh', display: 'grid', placeItems: 'center' }}>
        <CircularProgress />
      </Box>
    )
  }

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setSubmitting(true)
    setError('')
    try {
      await login(username, password)
    } catch {
      setError('Invalid credentials')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'grid',
        placeItems: 'center',
        background: 'linear-gradient(145deg, #0B3D5C 0%, #1F8A70 55%, #F3F6F9 55%)',
        px: 2,
      }}
    >
      <Paper sx={{ p: 4, width: '100%', maxWidth: 420 }} elevation={3}>
        <Typography variant="h4" gutterBottom>
          KubePilotGO
        </Typography>
        <Typography color="text.secondary" sx={{ mb: 3 }}>
          Sign in to manage your Kubernetes cluster
        </Typography>
        {error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {error}
          </Alert>
        )}
        <Box component="form" onSubmit={onSubmit} sx={{ display: 'grid', gap: 2 }}>
          <TextField label="Username" value={username} onChange={(e) => setUsername(e.target.value)} required />
          <TextField
            label="Password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <Button type="submit" variant="contained" size="large" disabled={submitting || loading}>
            {submitting ? 'Signing in…' : 'Sign in'}
          </Button>
        </Box>
        {oidcConfigured ? (
          <>
            <Divider sx={{ my: 2 }}>or</Divider>
            <Button fullWidth variant="outlined" href="/api/v1/auth/oidc/login">
              Sign in with OIDC
            </Button>
          </>
        ) : (
          <Typography variant="caption" color="text.secondary" sx={{ mt: 2, display: 'block' }}>
            OIDC login appears here when OIDC_* env vars are configured.
          </Typography>
        )}
      </Paper>
    </Box>
  )
}
