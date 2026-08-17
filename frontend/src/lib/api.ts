import axios from 'axios'
import type {
  AnalyticsSummary,
  ApiEnvelope,
  Ticket,
  TicketListResult,
  TicketPriority,
  TicketStatus,
  User,
} from '../types'

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

export const api = axios.create({ baseURL: API_URL })

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('supportiq_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// A 401 mid-session means the token expired or was revoked. Bounce to
// login rather than leaving the UI stuck on failed requests. Skipped for
// the auth endpoints themselves so login/register can show their own
// "invalid credentials" message instead of a hard redirect.
api.interceptors.response.use(
  (response) => response,
  (error) => {
    const isAuthEndpoint = error.config?.url?.startsWith('/api/v1/auth/')
    if (error.response?.status === 401 && !isAuthEndpoint) {
      localStorage.removeItem('supportiq_token')
      localStorage.removeItem('supportiq_user')
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  },
)

// Every API error handler in this app reads err.response?.data?.error, set
// by this interceptor's counterpart on the Go side (pkg/response.Error).
export function apiErrorMessage(err: unknown, fallback: string): string {
  if (axios.isAxiosError(err)) {
    const data = err.response?.data as ApiEnvelope<unknown> | undefined
    if (data?.error) return data.error
  }
  return fallback
}

export interface AuthResponse {
  token: string
  user: User
}

export const authApi = {
  register: (input: { name: string; email: string; password: string }) =>
    api
      .post<ApiEnvelope<AuthResponse>>('/api/v1/auth/register', input)
      .then((r) => r.data.data!),
  login: (input: { email: string; password: string }) =>
    api
      .post<ApiEnvelope<AuthResponse>>('/api/v1/auth/login', input)
      .then((r) => r.data.data!),
  me: () => api.get<ApiEnvelope<User>>('/api/v1/auth/me').then((r) => r.data.data!),
}

export const usersApi = {
  list: () => api.get<ApiEnvelope<User[]>>('/api/v1/users').then((r) => r.data.data!),
  updateRole: (id: string, role: string) =>
    api
      .patch<ApiEnvelope<User>>(`/api/v1/users/${id}/role`, { role })
      .then((r) => r.data.data!),
}

export interface CreateTicketInput {
  title: string
  description: string
  category: string
}

export interface ListTicketsParams {
  status?: TicketStatus | ''
  priority?: TicketPriority | ''
  page?: number
  limit?: number
}

export interface UpdateTicketInput {
  status?: TicketStatus
  priority?: TicketPriority
  assignedTo?: string
}

export const ticketsApi = {
  list: (params: ListTicketsParams) =>
    api
      .get<ApiEnvelope<TicketListResult>>('/api/v1/tickets', { params })
      .then((r) => r.data.data!),
  get: (id: string) =>
    api.get<ApiEnvelope<Ticket>>(`/api/v1/tickets/${id}`).then((r) => r.data.data!),
  create: (input: CreateTicketInput) =>
    api.post<ApiEnvelope<Ticket>>('/api/v1/tickets', input).then((r) => r.data.data!),
  update: (id: string, input: UpdateTicketInput) =>
    api
      .patch<ApiEnvelope<Ticket>>(`/api/v1/tickets/${id}`, input)
      .then((r) => r.data.data!),
  delete: (id: string) => api.delete(`/api/v1/tickets/${id}`),
}

export const analyticsApi = {
  summary: () =>
    api
      .get<ApiEnvelope<AnalyticsSummary>>('/api/v1/analytics/summary')
      .then((r) => r.data.data!),
}
