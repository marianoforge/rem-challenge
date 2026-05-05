import { useState } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import { EmptyState } from '@/components/shared/EmptyState'
import { PageHeader } from '@/components/shared/PageHeader'
import { CandidateCard } from '../components/CandidateCard'
import { CandidatePagination } from '../components/CandidatePagination'
import { useCandidates } from '../hooks/useCandidates'

function CandidateCardSkeleton() {
  return (
    <div className="flex flex-col gap-4 rounded-xl border bg-card p-5">
      <div className="flex items-center gap-3">
        <Skeleton className="size-12 rounded-full" />
        <div className="flex flex-col gap-2">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-3 w-48" />
        </div>
      </div>
      <Skeleton className="h-3 w-24" />
      <div className="flex gap-1">
        <Skeleton className="h-5 w-12 rounded-full" />
        <Skeleton className="h-5 w-16 rounded-full" />
      </div>
    </div>
  )
}

export function CandidatesListPage() {
  const [page, setPage] = useState(1)
  const { data, isLoading, isError } = useCandidates(page)

  return (
    <div>
      <PageHeader title="Candidates" />

      {isError && (
        <p className="text-sm text-destructive">Failed to load candidates. Please try again.</p>
      )}

      {isLoading && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <CandidateCardSkeleton key={i} />
          ))}
        </div>
      )}

      {!isLoading && !isError && data && (
        <>
          {data.candidates.length === 0 ? (
            <EmptyState
              title="No candidates yet"
              description="Add your first candidate to get started."
            />
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {data.candidates.map((candidate) => (
                <CandidateCard key={candidate.id} candidate={candidate} />
              ))}
            </div>
          )}

          <CandidatePagination pagination={data.pagination} onPageChange={setPage} />
        </>
      )}
    </div>
  )
}
