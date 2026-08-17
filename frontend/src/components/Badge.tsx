import { cn } from '../lib/utils'
import type { TicketPriority, TicketStatus } from '../types'

const statusStyles: Record<TicketStatus, string> = {
  open: 'bg-sky-100 text-sky-700 ring-sky-200',
  in_progress: 'bg-amber-100 text-amber-700 ring-amber-200',
  resolved: 'bg-emerald-100 text-emerald-700 ring-emerald-200',
  closed: 'bg-slate-100 text-slate-600 ring-slate-200',
}

const statusLabels: Record<TicketStatus, string> = {
  open: 'Open',
  in_progress: 'In Progress',
  resolved: 'Resolved',
  closed: 'Closed',
}

export function StatusBadge({ status }: { status: TicketStatus }) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium ring-1 ring-inset',
        statusStyles[status],
      )}
    >
      {statusLabels[status]}
    </span>
  )
}

const priorityStyles: Record<TicketPriority, string> = {
  low: 'bg-emerald-100 text-emerald-700 ring-emerald-200',
  medium: 'bg-sky-100 text-sky-700 ring-sky-200',
  high: 'bg-orange-100 text-orange-700 ring-orange-200',
  urgent: 'bg-red-100 text-red-700 ring-red-200',
}

const priorityLabels: Record<TicketPriority, string> = {
  low: 'Low',
  medium: 'Medium',
  high: 'High',
  urgent: 'Urgent',
}

export function PriorityBadge({ priority }: { priority: TicketPriority }) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium ring-1 ring-inset',
        priorityStyles[priority],
      )}
    >
      {priorityLabels[priority]}
    </span>
  )
}

const roleStyles: Record<string, string> = {
  admin: 'bg-navy-800 text-white',
  agent: 'bg-navy-200 text-navy-800',
  user: 'bg-slate-100 text-slate-600',
}

export function RoleBadge({ role }: { role: string }) {
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold capitalize',
        roleStyles[role] ?? roleStyles.user,
      )}
    >
      {role}
    </span>
  )
}
