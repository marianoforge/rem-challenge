import { Button } from '@/components/ui/button'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import type { Pagination } from '../types'

interface CandidatePaginationProps {
  pagination: Pagination
  onPageChange: (page: number) => void
}

export function CandidatePagination({ pagination, onPageChange }: CandidatePaginationProps) {
  const { page, total_pages } = pagination

  if (total_pages <= 1) return null

  return (
    <div className="mt-8 flex items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-3">
      <Button
        variant="outline"
        size="sm"
        onClick={() => onPageChange(page - 1)}
        disabled={page <= 1}
      >
        <ChevronLeft className="size-4" />
        Previous
      </Button>

      <span className="px-4 text-sm text-slate-600">
        Page <span className="font-semibold text-slate-900">{page}</span> of{' '}
        <span className="font-semibold text-slate-900">{total_pages}</span>
      </span>

      <Button
        variant="outline"
        size="sm"
        onClick={() => onPageChange(page + 1)}
        disabled={page >= total_pages}
      >
        Next
        <ChevronRight className="size-4" />
      </Button>
    </div>
  )
}
