import { Link, useNavigate, useParams } from 'react-router-dom'
import { ArrowLeft } from 'lucide-react'
import { ApiError } from '@/lib/http'
import { Skeleton } from '@/components/ui/skeleton'
import { CandidateForm } from '../components/CandidateForm'
import { useCandidate } from '../hooks/useCandidate'
import { useCreateCandidate } from '../hooks/useCreateCandidate'
import { useUpdateCandidate } from '../hooks/useUpdateCandidate'

interface CandidateFormPageProps {
  mode: 'create' | 'edit'
}

function FormShell({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  return (
    <div className="space-y-6">
      <Link
        to="/"
        className="inline-flex items-center gap-1.5 text-sm text-slate-600 hover:text-indigo-700 transition-colors"
      >
        <ArrowLeft className="size-4" />
        Back to candidates
      </Link>
      <div className="overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm">
        <div className="border-b border-slate-100 px-8 py-6">
          <h1 className="text-xl font-bold tracking-tight text-slate-900">{title}</h1>
          <p className="mt-1 text-sm text-slate-600">{description}</p>
        </div>
        <div className="p-8">{children}</div>
      </div>
    </div>
  )
}

function CreateForm() {
  const navigate = useNavigate()
  const { mutate, isPending, error } = useCreateCandidate()

  function handleSubmit(data: FormData) {
    mutate(data, {
      onSuccess: (created) => navigate(`/candidates/${created.id}`),
    })
  }

  return (
    <FormShell title="New candidate" description="Add someone to your talent pipeline.">
      <CandidateForm
        mode="create"
        isPending={isPending}
        error={error instanceof ApiError ? error : null}
        onSubmit={handleSubmit}
        onCancel={() => navigate('/')}
      />
    </FormShell>
  )
}

function EditForm() {
  const params = useParams<{ id: string }>()
  const id = Number(params.id)
  const navigate = useNavigate()
  const { data: candidate, isLoading, isError } = useCandidate(id)
  const { mutate, isPending, error } = useUpdateCandidate(id)

  function handleSubmit(data: FormData) {
    mutate(data, {
      onSuccess: (updated) => navigate(`/candidates/${updated.id}`),
    })
  }

  if (isLoading) {
    return (
      <FormShell title="Edit candidate" description="Update candidate information.">
        <div className="space-y-4">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      </FormShell>
    )
  }

  if (isError || !candidate) {
    return (
      <FormShell title="Edit candidate" description="Update candidate information.">
        <div className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-700">
          Could not load candidate. They may have been deleted or do not exist.
        </div>
      </FormShell>
    )
  }

  return (
    <FormShell
      title="Edit candidate"
      description={`Update ${candidate.first_name} ${candidate.last_name}'s information.`}
    >
      <CandidateForm
        mode="edit"
        defaultCandidate={candidate}
        isPending={isPending}
        error={error instanceof ApiError ? error : null}
        onSubmit={handleSubmit}
        onCancel={() => navigate(`/candidates/${candidate.id}`)}
      />
    </FormShell>
  )
}

export function CandidateFormPage({ mode }: CandidateFormPageProps) {
  return mode === 'create' ? <CreateForm /> : <EditForm />
}
