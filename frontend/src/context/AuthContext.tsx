import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, getAccessToken, getRefreshToken, setTokens } from '../api/client'
import type { User } from '../types'

type AuthResponse = {
  accessToken: string
  refreshToken: string
  user: User
}

type AuthContextValue = {
  user: User | null
  accessToken: string | null
  refreshToken: string | null
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  completeOIDCLogin: (accessToken: string, refreshToken: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [accessToken, setAccessToken] = useState<string | null>(() => getAccessToken())
  const [refreshToken, setRefreshToken] = useState<string | null>(() => getRefreshToken())
  const [loading, setLoading] = useState(true)

  const clearAuth = useCallback(() => {
    setTokens(null, null)
    setAccessToken(null)
    setRefreshToken(null)
    setUser(null)
  }, [])

  const saveAuth = useCallback((data: AuthResponse) => {
    setTokens(data.accessToken, data.refreshToken)
    setAccessToken(data.accessToken)
    setRefreshToken(data.refreshToken)
    setUser(data.user)
  }, [])

  useEffect(() => {
    let refreshRequest: Promise<AuthResponse> | null = null
    const interceptor = api.interceptors.response.use(
      (response) => response,
      async (error: unknown) => {
        const axiosError = error as {
          config?: { _retry?: boolean; url?: string; headers?: Record<string, string> }
          response?: { status?: number }
        }
        const request = axiosError.config
        const isAuthRequest = request?.url === '/auth/login' || request?.url === '/auth/refresh'

        if (axiosError.response?.status !== 401 || !request || request._retry || isAuthRequest) {
          return Promise.reject(error)
        }

        const storedRefreshToken = getRefreshToken()
        if (!storedRefreshToken) {
          clearAuth()
          return Promise.reject(error)
        }

        request._retry = true
        try {
          refreshRequest ??= api
            .post<AuthResponse>('/auth/refresh', { refreshToken: storedRefreshToken })
            .then((response) => response.data)
          const data = await refreshRequest
          saveAuth(data)
          request.headers = { ...request.headers, Authorization: `Bearer ${data.accessToken}` }
          return api(request)
        } catch (refreshError) {
          clearAuth()
          return Promise.reject(refreshError)
        } finally {
          refreshRequest = null
        }
      },
    )
    return () => api.interceptors.response.eject(interceptor)
  }, [clearAuth, saveAuth])

  const loadUser = useCallback(async () => {
    if (!getAccessToken()) {
      setUser(null)
      setLoading(false)
      return
    }
    try {
      const { data } = await api.get<User>('/auth/me')
      setUser(data)
    } catch {
      clearAuth()
    } finally {
      setLoading(false)
    }
  }, [clearAuth])

  useEffect(() => {
    void loadUser()
  }, [loadUser])

  const login = useCallback(async (username: string, password: string) => {
    const { data } = await api.post<AuthResponse>('/auth/login', { username, password })
    saveAuth(data)
  }, [saveAuth])

  const completeOIDCLogin = useCallback(async (nextAccess: string, nextRefresh: string) => {
    setTokens(nextAccess, nextRefresh)
    setAccessToken(nextAccess)
    setRefreshToken(nextRefresh)
    const { data } = await api.get<User>('/auth/me')
    setUser(data)
  }, [])

  const logout = useCallback(async () => {
    try {
      await api.post('/auth/logout', { refreshToken: getRefreshToken() })
    } finally {
      clearAuth()
    }
  }, [clearAuth])

  const value = useMemo(
    () => ({ user, accessToken, refreshToken, loading, login, completeOIDCLogin, logout }),
    [user, accessToken, refreshToken, loading, login, completeOIDCLogin, logout],
  )
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuthContext() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuthContext must be used within AuthProvider')
  return ctx
}
