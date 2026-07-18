import { Box, CircularProgress, CssBaseline, ThemeProvider } from '@mui/material'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { lazy, Suspense } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AppLayout } from './components/AppLayout'
import { ProtectedRoute } from './components/ProtectedRoute'
import { AuthProvider } from './context/AuthContext'
import { ClusterProvider } from './context/ClusterContext'
import { theme } from './theme'

const queryClient = new QueryClient()
const AlertsPage = lazy(() => import('./pages/alerts/AlertsPage').then((module) => ({ default: module.AlertsPage })))
const ClustersPage = lazy(() => import('./pages/clusters/ClustersPage').then((module) => ({ default: module.ClustersPage })))
const ConfigMapsPage = lazy(() => import('./pages/configmaps/ConfigMapsPage'))
const DashboardPage = lazy(() => import('./pages/dashboard/DashboardPage').then((module) => ({ default: module.DashboardPage })))
const DeploymentsPage = lazy(() => import('./pages/deployments/DeploymentsPage').then((module) => ({ default: module.DeploymentsPage })))
const HelmPage = lazy(() => import('./pages/helm/HelmPage'))
const IngressPage = lazy(() => import('./pages/ingress/IngressPage'))
const LoginPage = lazy(() => import('./pages/login/LoginPage').then((module) => ({ default: module.LoginPage })))
const LogsPage = lazy(() => import('./pages/logs/LogsPage').then((module) => ({ default: module.LogsPage })))
const MetricsPage = lazy(() => import('./pages/metrics/MetricsPage').then((module) => ({ default: module.MetricsPage })))
const MonitoringPage = lazy(() => import('./pages/monitoring/MonitoringPage'))
const NamespacesPage = lazy(() => import('./pages/namespaces/NamespacesPage'))
const NodesPage = lazy(() => import('./pages/nodes/NodesPage').then((module) => ({ default: module.NodesPage })))
const PodsPage = lazy(() => import('./pages/pods/PodsPage').then((module) => ({ default: module.PodsPage })))
const ResourcesPage = lazy(() => import('./pages/resources/ResourcesPage'))
const ScalingPage = lazy(() => import('./pages/scaling/ScalingPage'))
const SecretsPage = lazy(() => import('./pages/secrets/SecretsPage'))
const ServicesPage = lazy(() => import('./pages/services/ServicesPage'))
const SettingsPage = lazy(() => import('./pages/settings/SettingsPage').then((module) => ({ default: module.SettingsPage })))
const StoragePage = lazy(() => import('./pages/storage/StoragePage'))
const TerminalPage = lazy(() => import('./pages/terminal/TerminalPage').then((module) => ({ default: module.TerminalPage })))
const UsersPage = lazy(() => import('./pages/users/UsersPage'))
const YamlPage = lazy(() => import('./pages/yaml/YamlPage'))

function PageFallback() {
  return (
    <Box sx={{ minHeight: '100vh', display: 'grid', placeItems: 'center' }}>
      <CircularProgress />
    </Box>
  )
}

export default function App() {
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <ClusterProvider>
            <BrowserRouter>
              <Suspense fallback={<PageFallback />}>
                <Routes>
                  <Route path="/login" element={<LoginPage />} />
                  <Route element={<ProtectedRoute />}>
                    <Route element={<AppLayout />}>
                      <Route path="/" element={<DashboardPage />} />
                      <Route path="/clusters" element={<ClustersPage />} />
                      <Route path="/nodes" element={<NodesPage />} />
                      <Route path="/namespaces" element={<NamespacesPage />} />
                      <Route path="/pods" element={<PodsPage />} />
                      <Route path="/deployments" element={<DeploymentsPage />} />
                      <Route path="/services" element={<ServicesPage />} />
                      <Route path="/ingress" element={<IngressPage />} />
                      <Route path="/configmaps" element={<ConfigMapsPage />} />
                      <Route path="/secrets" element={<SecretsPage />} />
                      <Route path="/storage" element={<StoragePage />} />
                      <Route path="/helm" element={<HelmPage />} />
                      <Route path="/scaling" element={<ScalingPage />} />
                      <Route path="/monitoring" element={<MonitoringPage />} />
                      <Route path="/metrics" element={<MetricsPage />} />
                      <Route path="/logs" element={<LogsPage />} />
                      <Route path="/alerts" element={<AlertsPage />} />
                      <Route path="/terminal" element={<TerminalPage />} />
                      <Route path="/yaml" element={<YamlPage />} />
                      <Route path="/resources" element={<ResourcesPage />} />
                      <Route path="/users" element={<UsersPage />} />
                      <Route path="/settings" element={<SettingsPage />} />
                    </Route>
                  </Route>
                  <Route path="*" element={<Navigate to="/" replace />} />
                </Routes>
              </Suspense>
            </BrowserRouter>
          </ClusterProvider>
        </AuthProvider>
      </QueryClientProvider>
    </ThemeProvider>
  )
}
