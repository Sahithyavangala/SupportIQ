import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowLeft,
  Sparkles,
  Trash2,
  UserRound,
  Smile,
  Frown,
  Meh,
} from 'lucide-react'
import { toast } from 'sonner'
import { ticketsApi, apiErrorMessage } from '../lib/api'
import { useAuth } from '../lib/auth'
import { formatDate } from '../lib/utils'
import { PriorityBadge, StatusBadge } from '../components/Badge'
import { Button, Card, Label, Select } from '../components/ui'
import { PageSpinner } from '../components/Spinner'
import { ConfirmDialog } from '../components/ConfirmDialog'
import type { TicketPriority, TicketStatus } from '../types'

const sentimentIcon: Record<string, React.ReactNode> = {
  positive: <Smile className="h-4 w-4 text-emerald-600" />,
  negative: <Frown className="h-4 w-4 text-red-600" />,
  neutral: <Meh className="h-4 w-4 text-slate-500" />,
}

export function TicketDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const [deleteOpen, setDeleteOpen] = useState(false)

  const canManage = user?.role === 'agent' || user?.role === 'admin'
  const canDelete = user?.role === 'admin'

  const { data: ticket, isLoading } = useQuery({
    queryKey: ['ticket', id],
    queryFn: () => ticketsApi.get(id!),
    enabled: !!id,
    refetchInterval: (query) => (query.state.data?.aiAnalysis ? false : 3000),
  })

  const updateMutation = useMutation({
    mutationFn: (input: { status?: TicketStatus; priority?: TicketPriority }) =>
      ticketsApi.update(id!, input),
    onSuccess: (updated) => {
      queryClient.setQueryData(['ticket', id], updated)
      queryClient.invalidateQueries({ queryKey: ['tickets'] })
      toast.success('Ticket updated')
    },
    onError: (err) => toast.error(apiErrorMessage(err, 'Failed to update ticket')),
  })

  const deleteMutation = useMutation({
    mutationFn: () => ticketsApi.delete(id!),
    onSuccess: () => {
      toast.success('Ticket deleted')
      queryClient.invalidateQueries({ queryKey: ['tickets'] })
      navigate('/')
    },
    onError: (err) => {
      toast.error(apiErrorMessage(err, 'Failed to delete ticket'))
      setDeleteOpen(false)
    },
  })

  if (isLoading) return <PageSpinner />
  if (!ticket) {
    return (
      <Card className="p-16 text-center">
        <p className="font-medium text-navy-800">Ticket not found</p>
      </Card>
    )
  }

  return (
    <div>
      <button
        onClick={() => navigate('/')}
        className="mb-6 flex items-center gap-1.5 text-sm font-medium text-navy-600 hover:text-navy-900"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to tickets
      </button>

      <div className="grid gap-6 lg:grid-cols-3">
        <div className="space-y-6 lg:col-span-2">
          <Card className="p-6">
            <div className="mb-3 flex flex-wrap items-center gap-2">
              <StatusBadge status={ticket.status} />
              <PriorityBadge priority={ticket.priority} />
              {ticket.category && (
                <span className="rounded-full bg-navy-50 px-2.5 py-1 text-xs font-medium text-navy-600">
                  {ticket.category}
                </span>
              )}
            </div>
            <h1 className="text-xl font-bold text-navy-950">{ticket.title}</h1>
            <p className="mt-3 whitespace-pre-wrap text-sm leading-relaxed text-slate-600">
              {ticket.description}
            </p>
            <div className="mt-6 flex flex-wrap gap-x-6 gap-y-1 text-xs text-slate-400">
              <span>Created {formatDate(ticket.createdAt)}</span>
              <span>Updated {formatDate(ticket.updatedAt)}</span>
            </div>
          </Card>

          <Card className="p-6">
            <h2 className="mb-4 flex items-center gap-2 text-sm font-semibold text-navy-950">
              <Sparkles className="h-4 w-4 text-navy-500" />
              AI Analysis
            </h2>
            {ticket.aiAnalysis ? (
              <div className="space-y-4">
                <p className="text-sm text-slate-600">{ticket.aiAnalysis.summary}</p>
                <div className="flex flex-wrap gap-6 text-sm">
                  <div>
                    <p className="text-xs uppercase tracking-wide text-slate-400">Category</p>
                    <p className="font-medium text-navy-800 capitalize">
                      {ticket.aiAnalysis.category || '—'}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs uppercase tracking-wide text-slate-400">Sentiment</p>
                    <p className="flex items-center gap-1.5 font-medium capitalize text-navy-800">
                      {sentimentIcon[ticket.aiAnalysis.sentiment ?? '']}
                      {ticket.aiAnalysis.sentiment || '—'}
                    </p>
                  </div>
                  <div>
                    <p className="text-xs uppercase tracking-wide text-slate-400">Confidence</p>
                    <p className="font-medium text-navy-800">
                      {ticket.aiAnalysis.confidence
                        ? `${Math.round(ticket.aiAnalysis.confidence * 100)}%`
                        : '—'}
                    </p>
                  </div>
                </div>
              </div>
            ) : (
              <p className="flex items-center gap-2 text-sm text-navy-400">
                <Sparkles className="h-4 w-4 animate-pulse" />
                Analyzing ticket in the background… this updates automatically.
              </p>
            )}
          </Card>
        </div>

        <div className="space-y-6">
          {canManage && (
            <Card className="p-6">
              <h2 className="mb-4 text-sm font-semibold text-navy-950">Manage ticket</h2>
              <div className="space-y-4">
                <div>
                  <Label htmlFor="status">Status</Label>
                  <Select
                    id="status"
                    value={ticket.status}
                    disabled={updateMutation.isPending}
                    onChange={(e) =>
                      updateMutation.mutate({ status: e.target.value as TicketStatus })
                    }
                  >
                    <option value="open">Open</option>
                    <option value="in_progress">In Progress</option>
                    <option value="resolved">Resolved</option>
                    <option value="closed">Closed</option>
                  </Select>
                </div>
                <div>
                  <Label htmlFor="priority">Priority</Label>
                  <Select
                    id="priority"
                    value={ticket.priority}
                    disabled={updateMutation.isPending}
                    onChange={(e) =>
                      updateMutation.mutate({ priority: e.target.value as TicketPriority })
                    }
                  >
                    <option value="low">Low</option>
                    <option value="medium">Medium</option>
                    <option value="high">High</option>
                    <option value="urgent">Urgent</option>
                  </Select>
                </div>
              </div>
            </Card>
          )}

          <Card className="p-6">
            <h2 className="mb-4 text-sm font-semibold text-navy-950">Details</h2>
            <dl className="space-y-3 text-sm">
              <div className="flex items-center justify-between">
                <dt className="flex items-center gap-1.5 text-slate-500">
                  <UserRound className="h-3.5 w-3.5" /> Assigned to
                </dt>
                <dd className="font-medium text-navy-800">
                  {ticket.assignedTo ? ticket.assignedTo.slice(0, 8) : 'Unassigned'}
                </dd>
              </div>
            </dl>
          </Card>

          {canDelete && (
            <Button
              variant="danger"
              className="w-full"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 className="h-4 w-4" />
              Delete ticket
            </Button>
          )}
        </div>
      </div>

      <ConfirmDialog
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onConfirm={() => deleteMutation.mutate()}
        title="Delete ticket"
        message="This permanently deletes the ticket. This action cannot be undone."
        confirmLabel="Delete"
        loading={deleteMutation.isPending}
      />
    </div>
  )
}
