import axios from 'axios'

const ACCESS_TOKEN_KEY = 'kubepilotgo_access_token'
const REFRESH_TOKEN_KEY = 'kubepilotgo_refresh_token'

export function getToken(): string | null {
  return getAccessToken()
}

export function getAccessToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

export function setTokens(accessToken: string | null, refreshToken: string | null) {
  if (accessToken) localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  else localStorage.removeItem(ACCESS_TOKEN_KEY)

  if (refreshToken) localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
  else localStorage.removeItem(REFRESH_TOKEN_KEY)
}

export function setToken(token: string | null) {
  setTokens(token, getRefreshToken())
}

export const api = axios.create({
  baseURL: '/api/v1',
})

export const legacyApi = axios.create({
  baseURL: '/api',
})

api.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  const clusterId = localStorage.getItem('kubepilotgo_selected_cluster_id')
  if (clusterId) {
    config.headers['X-Cluster-ID'] = clusterId
  }
  return config
})

export function wsURL(path: string): string {
  const token = getAccessToken()
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws'
  const normalizedPath = path.startsWith('/') ? path : `/ws/v1/${path.replace(/^\/+/, '')}`
  const params = new URLSearchParams()
  if (token) params.set('token', token)
  const clusterId = localStorage.getItem('kubepilotgo_selected_cluster_id')
  if (clusterId) params.set('clusterId', clusterId)
  const qs = params.toString() ? `${normalizedPath.includes('?') ? '&' : '?'}${params}` : ''
  return `${proto}://${window.location.host}${normalizedPath}${qs}`
}
