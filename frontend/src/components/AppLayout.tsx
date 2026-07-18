import {
  AppBar,
  Box,
  Button,
  Container,
  Drawer,
  FormControl,
  InputLabel,
  List,
  ListItemButton,
  ListItemText,
  MenuItem,
  Select,
  Toolbar,
  Typography,
} from '@mui/material'
import { useQuery } from '@tanstack/react-query'
import { Link as RouterLink, Outlet, useLocation } from 'react-router-dom'
import { listManagedClusters } from '../api/managedClusters'
import { useCluster } from '../context/ClusterContext'
import { useAuth } from '../hooks/useAuth'

const width = 240

const nav = [
  { to: '/', label: 'Dashboard' },
  { to: '/clusters', label: 'Clusters' },
  { to: '/nodes', label: 'Nodes' },
  { to: '/namespaces', label: 'Namespaces' },
  { to: '/pods', label: 'Pods' },
  { to: '/deployments', label: 'Deployments' },
  { to: '/services', label: 'Services' },
  { to: '/ingress', label: 'Ingress' },
  { to: '/configmaps', label: 'ConfigMaps' },
  { to: '/secrets', label: 'Secrets' },
  { to: '/storage', label: 'Storage' },
  { to: '/helm', label: 'Helm' },
  { to: '/scaling', label: 'Scaling' },
  { to: '/monitoring', label: 'Monitoring' },
  { to: '/metrics', label: 'Metrics' },
  { to: '/logs', label: 'Logs' },
  { to: '/alerts', label: 'Alerts' },
  { to: '/terminal', label: 'Terminal' },
  { to: '/yaml', label: 'YAML' },
  { to: '/resources', label: 'Resources' },
  { to: '/users', label: 'Users' },
  { to: '/settings', label: 'Settings' },
]

export function AppLayout() {
  const { user, logout } = useAuth()
  const { selectedClusterId, setSelectedClusterId } = useCluster()
  const location = useLocation()
  const clusters = useQuery({ queryKey: ['managed-clusters'], queryFn: listManagedClusters, retry: false })

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh' }}>
      <AppBar position="fixed" sx={{ zIndex: (t) => t.zIndex.drawer + 1 }}>
        <Toolbar sx={{ gap: 2 }}>
          <Typography variant="h6" sx={{ flexGrow: 1, letterSpacing: 0.4 }}>
            KubePilotGO
          </Typography>
          <FormControl size="small" sx={{ minWidth: 200, bgcolor: 'rgba(255,255,255,0.12)', borderRadius: 1 }}>
            <InputLabel sx={{ color: 'inherit' }}>Cluster</InputLabel>
            <Select
              label="Cluster"
              value={selectedClusterId == null ? '' : String(selectedClusterId)}
              onChange={(e) => {
                const value = String(e.target.value)
                setSelectedClusterId(value === '' ? null : Number(value))
              }}
              sx={{ color: 'inherit', '.MuiOutlinedInput-notchedOutline': { borderColor: 'rgba(255,255,255,0.3)' } }}
            >
              <MenuItem value="">
                <em>Default runtime</em>
              </MenuItem>
              {(clusters.data ?? []).map((c) => (
                <MenuItem key={c.id} value={String(c.id)}>
                  {c.name}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
          <Typography variant="body2">{user?.username}</Typography>
          <Button color="inherit" onClick={logout}>
            Logout
          </Button>
        </Toolbar>
      </AppBar>
      <Drawer
        variant="permanent"
        sx={{
          width,
          [`& .MuiDrawer-paper`]: { width, boxSizing: 'border-box', pt: 8 },
        }}
      >
        <List>
          {nav.map((item) => (
            <ListItemButton
              key={item.to}
              component={RouterLink}
              to={item.to}
              selected={location.pathname === item.to}
            >
              <ListItemText primary={item.label} />
            </ListItemButton>
          ))}
        </List>
      </Drawer>
      <Box component="main" sx={{ flexGrow: 1, p: 3, pt: 11 }}>
        <Container maxWidth="xl">
          <Outlet />
        </Container>
      </Box>
    </Box>
  )
}
