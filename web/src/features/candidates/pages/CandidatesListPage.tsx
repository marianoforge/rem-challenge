import { useState } from 'react'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { EmptyState } from '@/components/shared/EmptyState'
import { PageHeader } from '@/components/shared/PageHeader'
import { CandidateCard } from '../components/CandidateCard'
import { CandidatePagination } from '../components/CandidatePagination'
import { CreateCandidateModal } from '../components/CandidateFormModal'
import { CandidateDetailModal } from '../components/CandidateDetailModal'
import type { Candidate } from '../types'
import { useCandidates } from '../hooks/useCandidates'

function CandidateCardSkeleton() {
  return (
    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white">
      <Skeleton className="h-14 rounded-none" />
      <div className="-mt-10 flex flex-col gap-4 px-5 pb-5">
        <Skeleton className="size-16 rounded-full ring-4 ring-white" />
        <div className="space-y-2">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-3 w-48" />
          <Skeleton className="h-3 w-36" />
        </div>
        <div className="flex gap-1.5">
          <Skeleton className="h-5 w-14 rounded-full" />
          <Skeleton className="h-5 w-20 rounded-full" />
        </div>
      </div>
    </div>
  )
}

export function CandidatesListPage() {
  const [page, setPage] = useState(1)
  const [createOpen, setCreateOpen] = useState(false)
  const [selected, setSelected] = useState<Candidate | null>(null)
  const { data, isLoading, isError } = useCandidates(page)

  const total = data?.total ?? 0
  const description =
    total === 0
      ? 'Build your talent pipeline'
      : `${total} ${total === 1 ? 'candidate' : 'candidates'} in your pipeline`

  return (
    <div>
      <PageHeader title="Candidates" description={description}>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="size-4" />
          New candidate
        </Button>
      </PageHeader>

      {isError && (
        <div className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          Failed to load candidates. Please try again.
        </div>
      )}

      {isLoading && (
        <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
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
              action={
                <Button onClick={() => setCreateOpen(true)}>
                  <Plus className="size-4" />
                  Add candidate
                </Button>
              }
            />
          ) : (
            <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
              {data.candidates.map((candidate) => (
                <CandidateCard
                  key={candidate.id}
                  candidate={candidate}
                  onClick={() => setSelected(candidate)}
                />
              ))}
            </div>
          )}

          <CandidatePagination pagination={data.pagination} onPageChange={setPage} />
        </>
      )}

      <CreateCandidateModal open={createOpen} onOpenChange={setCreateOpen} />
      <CandidateDetailModal
        candidate={selected}
        onOpenChange={(open) => !open && setSelected(null)}
        onUpdated={(updated) => setSelected(updated)}
      />
    </div>
  )
}
