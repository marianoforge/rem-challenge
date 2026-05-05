import { UserPlus } from 'lucide-react'
import type { ReactNode } from 'react'

interface EmptyStateProps {
  title: string
  description?: string
  action?: ReactNode
}

export function EmptyState({ title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center gap-4 rounded-2xl border-2 border-dashed border-slate-200 bg-white py-20 text-center">
      <div className="flex size-14 items-center justify-center rounded-full bg-indigo-50">
        <UserPlus className="size-6 text-indigo-600" />
      </div>
      <div>
        <p className="font-semibold text-slate-900">{title}</p>
        {description && (
          <p className="mt-1 text-sm text-slate-600">{description}</p>
        )}
      </div>
      {action}
    </div>
  )
}
