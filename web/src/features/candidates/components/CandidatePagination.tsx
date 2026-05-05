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
    <div className="flex items-center justify-center gap-4 pt-6">
      <Button
        variant="outline"
        size="sm"
        onClick={() => onPageChange(page - 1)}
        disabled={page <= 1}
      >
        <ChevronLeft className="size-4" />
        Previous
      </Button>

      <span className="text-sm text-muted-foreground">
        Page {page} of {total_pages}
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
