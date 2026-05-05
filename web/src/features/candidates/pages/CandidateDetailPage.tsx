import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { toast } from 'sonner'
import { ArrowLeft, Mail, Pencil, Phone, Trash2 } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { useCandidate } from '../hooks/useCandidate'
import { useDeleteCandidate } from '../hooks/useDeleteCandidate'

function initials(first: string, last: string) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase()
}

function DetailSkeleton() {
  return (
    <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white">
      <Skeleton className="h-32 rounded-none" />
      <div className="-mt-14 px-8 pb-8">
        <Skeleton className="size-28 rounded-full ring-4 ring-white" />
        <div className="mt-6 space-y-3">
          <Skeleton className="h-6 w-56" />
          <Skeleton className="h-4 w-72" />
          <Skeleton className="h-4 w-48" />
        </div>
      </div>
    </div>
  )
}

export function CandidateDetailPage() {
  const params = useParams<{ id: string }>()
  const id = Number(params.id)
  const navigate = useNavigate()
  const [confirmOpen, setConfirmOpen] = useState(false)
  const { data: candidate, isLoading, isError } = useCandidate(id)
  const { mutate: deleteMutate, isPending: isDeleting } = useDeleteCandidate()

  function handleDelete() {
    if (!candidate) return
    deleteMutate(candidate.id, {
      onSuccess: () => {
        toast.success(`${candidate.first_name} ${candidate.last_name} was deleted`)
        navigate('/')
      },
      onError: () => {
        toast.error('Could not delete candidate. Please try again.')
        setConfirmOpen(false)
      },
    })
  }

  return (
    <div className="space-y-6">
      <Link
        to="/"
        className="inline-flex items-center gap-1.5 text-sm text-slate-600 hover:text-indigo-700 transition-colors"
      >
        <ArrowLeft className="size-4" />
        Back to candidates
      </Link>

      {isLoading && <DetailSkeleton />}

      {isError && (
        <div className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          Could not load candidate. They may have been deleted or do not exist.
        </div>
      )}

      {candidate && (
        <article className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
          <div className="relative h-32 bg-gradient-to-br from-indigo-500 via-indigo-600 to-violet-600">
            <div className="absolute inset-0 bg-[radial-gradient(circle_at_30%_50%,rgba(255,255,255,0.15),transparent_60%)]" />
          </div>

          <div className="-mt-14 px-8 pb-8">
            <Avatar className="size-28 ring-4 ring-white shadow-md">
              <AvatarImage
                src={candidate.picture}
                alt={`${candidate.first_name} ${candidate.last_name}`}
              />
              <AvatarFallback className="text-3xl bg-indigo-100 text-indigo-700 font-bold">
                {initials(candidate.first_name, candidate.last_name)}
              </AvatarFallback>
            </Avatar>

            <div className="mt-6 flex flex-wrap items-start justify-between gap-4">
              <h1 className="text-2xl font-bold tracking-tight text-slate-900">
                {candidate.first_name} {candidate.last_name}
              </h1>
              <div className="flex gap-2">
                <Link
                  to={`/candidates/${candidate.id}/edit`}
                  className={buttonVariants({ variant: 'outline' })}
                >
                  <Pencil className="size-4" />
                  Edit
                </Link>
                <Button variant="destructive" onClick={() => setConfirmOpen(true)}>
                  <Trash2 className="size-4" />
                  Delete
                </Button>
              </div>
            </div>

            <div className="mt-6 grid gap-3 sm:grid-cols-2">
              <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-white shadow-sm">
                  <Mail className="size-4 text-indigo-600" />
                </div>
                <div className="min-w-0">
                  <p className="text-[11px] font-medium uppercase tracking-wider text-slate-500">
                    Email
                  </p>
                  <p className="truncate text-sm text-slate-900">{candidate.email}</p>
                </div>
              </div>

              <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-white shadow-sm">
                  <Phone className="size-4 text-indigo-600" />
                </div>
                <div className="min-w-0">
                  <p className="text-[11px] font-medium uppercase tracking-wider text-slate-500">
                    Phone
                  </p>
                  <p className="truncate text-sm text-slate-900">{candidate.phone}</p>
                </div>
              </div>
            </div>

            <div className="mt-6">
              <p className="text-xs font-medium text-slate-500 uppercase tracking-wider">
                Skills
              </p>
              {(candidate.skills ?? []).length === 0 ? (
                <p className="mt-2 text-sm text-slate-500">No skills listed.</p>
              ) : (
                <div className="mt-2 flex flex-wrap gap-1.5">
                  {(candidate.skills ?? []).map((skill) => (
                    <Badge key={skill} variant="secondary">
                      {skill}
                    </Badge>
                  ))}
                </div>
              )}
            </div>
          </div>
        </article>
      )}

      {candidate && (
        <ConfirmDialog
          open={confirmOpen}
          title="Delete candidate?"
          description={`This will permanently remove ${candidate.first_name} ${candidate.last_name} and their information. This action cannot be undone.`}
          confirmLabel="Delete"
          destructive
          loading={isDeleting}
          onConfirm={handleDelete}
          onCancel={() => setConfirmOpen(false)}
        />
      )}
    </div>
  )
}
