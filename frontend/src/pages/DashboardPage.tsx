import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus, Sparkles, Ticket as TicketIcon } from 'lucide-react'
import { toast } from 'sonner'
import { ticketsApi, apiErrorMessage, type CreateTicketInput } from '../lib/api'
import { useAuth } from '../lib/auth'
import { formatDate } from '../lib/utils'
import { PriorityBadge, StatusBadge } from '../components/Badge'
import { Button, Input, Label, Select, Textarea, Card } from '../components/ui'
import { Modal } from '../components/Modal'
import { SkeletonRow } from '../components/Spinner'
import type { TicketPriority, TicketStatus } from '../types'

export function DashboardPage() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [status, setStatus] = useState<TicketStatus | ''>('')
  const [priority, setPriority] = useState<TicketPriority | ''>('')
  const [page, setPage] = useState(1)
  const [createOpen, setCreateOpen] = useState(false)
  const limit = 10

  const { data, isLoading } = useQuery({
    queryKey: ['tickets', status, priority, page],
    queryFn: () => ticketsApi.list({ status, priority, page, limit }),
    refetchInterval: (query) => {
      const tickets = query.state.data?.tickets ?? []
      const pending = tickets.some((t) => !t.aiAnalysis)
      return pending ? 3000 : false
    },
  })

  const totalPages = data ? Math.max(1, Math.ceil(data.total / limit)) : 1

  return (
    <div>
      <div className="mb-8 flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-navy-950">Tickets</h1>
          <p className="mt-1 text-sm text-slate-500">
            {user?.role === 'user'
              ? 'Your submitted support tickets'
              : 'All support tickets across your team'}
          </p>
        </div>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4" />
          New Ticket
        </Button>
      </div>

      <div className="mb-6 flex flex-wrap gap-3">
        <Select
          className="w-auto"
          value={status}
          onChange={(e) => {
            setStatus(e.target.value as TicketStatus | '')
            setPage(1)
          }}
        >
          <option value="">All statuses</option>
          <option value="open">Open</option>
          <option value="in_progress">In Progress</option>
          <option value="resolved">Resolved</option>
          <option value="closed">Closed</option>
        </Select>
        <Select
          className="w-auto"
          value={priority}
          onChange={(e) => {
            setPriority(e.target.value as TicketPriority | '')
            setPage(1)
          }}
        >
          <option value="">All priorities</option>
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
          <option value="urgent">Urgent</option>
        </Select>
      </div>

      {isLoading ? (
        <div className="space-y-3">
          {Array.from({ length: 5 }).map((_, i) => (
            <SkeletonRow key={i} />
          ))}
        </div>
      ) : data && data.tickets.length > 0 ? (
        <div className="space-y-3">
          {data.tickets.map((ticket) => (
            <Card
              key={ticket.id}
              className="cursor-pointer p-4 transition-shadow hover:shadow-md"
            >
              <button
                onClick={() => navigate(`/tickets/${ticket.id}`)}
                className="w-full text-left"
              >
                <div className="flex items-start justify-between gap-4">
                  <div className="min-w-0 flex-1">
                    <h3 className="truncate font-semibold text-navy-950">{ticket.title}</h3>
                    <p className="mt-1 line-clamp-1 text-sm text-slate-500">
                      {ticket.description}
                    </p>
                    {ticket.aiAnalysis?.summary && (
                      <p className="mt-2 flex items-start gap-1.5 text-xs text-navy-500">
                        <Sparkles className="mt-0.5 h-3.5 w-3.5 shrink-0" />
                        {ticket.aiAnalysis.summary}
                      </p>
                    )}
                  </div>
                  <div className="flex shrink-0 flex-col items-end gap-2">
                    <div className="flex gap-2">
                      <StatusBadge status={ticket.status} />
                      <PriorityBadge priority={ticket.priority} />
                    </div>
                    <span className="text-xs text-slate-400">{formatDate(ticket.createdAt)}</span>
                  </div>
                </div>
                {!ticket.aiAnalysis && (
                  <p className="mt-2 flex items-center gap-1.5 text-xs text-navy-400">
                    <Sparkles className="h-3.5 w-3.5 animate-pulse" />
                    AI analysis in progress…
                  </p>
                )}
              </button>
            </Card>
          ))}
        </div>
      ) : (
        <Card className="flex flex-col items-center gap-3 p-16 text-center">
          <TicketIcon className="h-10 w-10 text-navy-200" />
          <p className="font-medium text-navy-800">No tickets yet</p>
          <p className="text-sm text-slate-500">Create your first ticket to get started.</p>
        </Card>
      )}

      {data && data.total > limit && (
        <div className="mt-6 flex items-center justify-between">
          <p className="text-sm text-slate-500">
            Page {page} of {totalPages} · {data.total} tickets
          </p>
          <div className="flex gap-2">
            <Button
              variant="secondary"
              disabled={page <= 1}
              onClick={() => setPage((p) => p - 1)}
            >
              Previous
            </Button>
            <Button
              variant="secondary"
              disabled={page >= totalPages}
              onClick={() => setPage((p) => p + 1)}
            >
              Next
            </Button>
          </div>
        </div>
      )}

      <CreateTicketModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={() => {
          queryClient.invalidateQueries({ queryKey: ['tickets'] })
        }}
      />
    </div>
  )
}

function CreateTicketModal({
  open,
  onClose,
  onCreated,
}: {
  open: boolean
  onClose: () => void
  onCreated: () => void
}) {
  const [form, setForm] = useState<CreateTicketInput>({
    title: '',
    description: '',
    category: '',
  })

  const mutation = useMutation({
    mutationFn: () => ticketsApi.create(form),
    onSuccess: () => {
      toast.success('Ticket created — AI analysis will appear shortly')
      setForm({ title: '', description: '', category: '' })
      onCreated()
      onClose()
    },
    onError: (err) => {
      toast.error(apiErrorMessage(err, 'Failed to create ticket'))
    },
  })

  return (
    <Modal open={open} onClose={onClose} title="New support ticket">
      <form
        onSubmit={(e) => {
          e.preventDefault()
          mutation.mutate()
        }}
        className="space-y-4"
      >
        <div>
          <Label htmlFor="title">Title</Label>
          <Input
            id="title"
            required
            value={form.title}
            onChange={(e) => setForm((f) => ({ ...f, title: e.target.value }))}
            placeholder="Unable to process payment"
          />
        </div>
        <div>
          <Label htmlFor="description">Description</Label>
          <Textarea
            id="description"
            required
            rows={4}
            value={form.description}
            onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            placeholder="Describe the issue in detail…"
          />
        </div>
        <div>
          <Label htmlFor="category">Category</Label>
          <Input
            id="category"
            value={form.category}
            onChange={(e) => setForm((f) => ({ ...f, category: e.target.value }))}
            placeholder="payment, auth, bug… (optional)"
          />
        </div>
        <div className="flex justify-end gap-3 pt-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            Create ticket
          </Button>
        </div>
      </form>
    </Modal>
  )
}
