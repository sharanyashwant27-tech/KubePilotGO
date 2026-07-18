import { Divider, Stack, Typography } from '@mui/material'
import { ResourceBrowser } from '../../components/ResourceBrowser'

export default function StoragePage() {
  return (
    <Stack spacing={3}>
      <Typography variant="h5">Storage</Typography>
      <ResourceBrowser title="PersistentVolumeClaims" kinds={['persistentvolumeclaims']} defaultKind="persistentvolumeclaims" />
      <Divider />
      <ResourceBrowser title="PersistentVolumes" kinds={['persistentvolumes']} defaultKind="persistentvolumes" showNamespace={false} />
      <Divider />
      <ResourceBrowser title="StorageClasses" kinds={['storageclasses']} defaultKind="storageclasses" showNamespace={false} />
    </Stack>
  )
}
