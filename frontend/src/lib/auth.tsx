import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { authApi } from './api'
import type { User } from '../types'

const TOKEN_KEY = 'supportiq_token'
const USER_KEY = 'supportiq_user'

interface AuthContextValue {
  user: User | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  register: (name: string, email: string, password: string) => Promise<void>
  logout: () => void
  setUser: (user: User) => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUserState] = useState<User | null>(() => {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as User) : null
  })
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const token = localStorage.getItem(TOKEN_KEY)
    if (!token) {
      setLoading(false)
      return
    }
    // Validate the stored token is still accepted by the server; if it
    // expired or was revoked, fall back to logged-out instead of trusting
    // stale localStorage state.
    authApi
      .me()
      .then((freshUser) => setUser(freshUser))
      .catch(() => logout())
      .finally(() => setLoading(false))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  function setUser(u: User) {
    localStorage.setItem(USER_KEY, JSON.stringify(u))
    setUserState(u)
  }

  async function login(email: string, password: string) {
    const res = await authApi.login({ email, password })
    localStorage.setItem(TOKEN_KEY, res.token)
    setUser(res.user)
  }

  async function register(name: string, email: string, password: string) {
    const res = await authApi.register({ name, email, password })
    localStorage.setItem(TOKEN_KEY, res.token)
    setUser(res.user)
  }

  function logout() {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
    setUserState(null)
  }

  return (
    <AuthContext.Provider value={{ user, loading, login, register, logout, setUser }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
