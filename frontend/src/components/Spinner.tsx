import { Loader2 } from 'lucide-react'

export function Spinner({ className }: { className?: string }) {
  return <Loader2 className={className ?? 'h-6 w-6 animate-spin text-navy-500'} />
}

export function PageSpinner() {
  return (
    <div className="flex flex-1 items-center justify-center py-24">
      <Spinner className="h-8 w-8 animate-spin text-navy-500" />
    </div>
  )
}

export function SkeletonRow() {
  return (
    <div className="animate-pulse rounded-xl border border-navy-100 bg-white p-4">
      <div className="mb-2 h-4 w-2/3 rounded bg-navy-100" />
      <div className="h-3 w-1/3 rounded bg-navy-50" />
    </div>
  )
}
