import { Alert, Stack } from '@mui/material'
import { ResourceBrowser } from '../../components/ResourceBrowser'

export default function SecretsPage() {
  return (
    <Stack spacing={2}>
      <Alert severity="info">Secret data values are redacted; only metadata and key counts are shown.</Alert>
      <ResourceBrowser title="Secrets" kinds={['secrets']} defaultKind="secrets" />
    </Stack>
  )
}
