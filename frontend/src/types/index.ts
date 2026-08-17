export type Role = 'admin' | 'agent' | 'user'

export interface User {
  id: string
  name: string
  email: string
  role: Role
  createdAt: string
}

export type TicketStatus = 'open' | 'in_progress' | 'resolved' | 'closed'
export type TicketPriority = 'low' | 'medium' | 'high' | 'urgent'

export interface AIAnalysis {
  category?: string
  sentiment?: string
  summary?: string
  confidence?: number
}

export interface Ticket {
  id: string
  title: string
  description: string
  category: string
  status: TicketStatus
  priority: TicketPriority
  createdBy: string
  assignedTo?: string
  aiAnalysis?: AIAnalysis
  createdAt: string
  updatedAt: string
}

export interface TicketListResult {
  tickets: Ticket[]
  page: number
  limit: number
  total: number
}

export interface AnalyticsSummary {
  total: number
  byStatus: Record<string, number>
  byPriority: Record<string, number>
  byCategory: Record<string, number>
}

export interface ApiEnvelope<T> {
  data?: T
  error?: string
}
