import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, CheckCircle2, TicketIcon as TicketIconBase, TrendingUp } from 'lucide-react'
import { analyticsApi } from '../lib/api'
import { Card } from '../components/ui'
import { PageSpinner } from '../components/Spinner'

const barColors: Record<string, string> = {
  open: 'bg-sky-500',
  in_progress: 'bg-amber-500',
  resolved: 'bg-emerald-500',
  closed: 'bg-slate-400',
  low: 'bg-emerald-500',
  medium: 'bg-sky-500',
  high: 'bg-orange-500',
  urgent: 'bg-red-500',
}

function BreakdownList({ title, data }: { title: string; data: Record<string, number> }) {
  const entries = Object.entries(data).sort((a, b) => b[1] - a[1])
  const max = Math.max(1, ...entries.map(([, v]) => v))

  return (
    <Card className="p-6">
      <h2 className="mb-4 text-sm font-semibold text-navy-950">{title}</h2>
      {entries.length === 0 ? (
        <p className="text-sm text-slate-400">No data yet</p>
      ) : (
        <div className="space-y-3">
          {entries.map(([key, value]) => (
            <div key={key}>
              <div className="mb-1 flex items-center justify-between text-sm">
                <span className="capitalize text-navy-700">{key.replace('_', ' ')}</span>
                <span className="font-medium text-navy-950">{value}</span>
              </div>
              <div className="h-2 w-full overflow-hidden rounded-full bg-navy-50">
                <div
                  className={`h-full rounded-full ${barColors[key] ?? 'bg-navy-400'}`}
                  style={{ width: `${(value / max) * 100}%` }}
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </Card>
  )
}

export function AnalyticsPage() {
  const { data, isLoading } = useQuery({
    queryKey: ['analytics'],
    queryFn: analyticsApi.summary,
  })

  if (isLoading) return <PageSpinner />
  if (!data) return null

  const open = data.byStatus.open ?? 0
  const urgent = data.byPriority.urgent ?? 0
  const resolved = data.byStatus.resolved ?? 0

  const stats = [
    { label: 'Total tickets', value: data.total, icon: TicketIconBase, color: 'text-navy-700' },
    { label: 'Open', value: open, icon: TrendingUp, color: 'text-sky-600' },
    { label: 'Urgent priority', value: urgent, icon: AlertTriangle, color: 'text-red-600' },
    { label: 'Resolved', value: resolved, icon: CheckCircle2, color: 'text-emerald-600' },
  ]

  return (
    <div>
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-navy-950">Analytics</h1>
        <p className="mt-1 text-sm text-slate-500">
          Live ticket metrics computed via MongoDB aggregation
        </p>
      </div>

      <div className="mb-6 grid grid-cols-2 gap-4 lg:grid-cols-4">
        {stats.map((stat) => (
          <Card key={stat.label} className="p-5">
            <stat.icon className={`mb-2 h-5 w-5 ${stat.color}`} />
            <p className="text-2xl font-bold text-navy-950">{stat.value}</p>
            <p className="text-sm text-slate-500">{stat.label}</p>
          </Card>
        ))}
      </div>

      <div className="grid gap-6 md:grid-cols-3">
        <BreakdownList title="By status" data={data.byStatus} />
        <BreakdownList title="By priority" data={data.byPriority} />
        <BreakdownList title="By AI category" data={data.byCategory} />
      </div>
    </div>
  )
}
