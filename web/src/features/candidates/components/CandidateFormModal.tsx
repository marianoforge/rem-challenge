import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import { ApiError } from '@/lib/http'
import { CandidateForm } from './CandidateForm'
import { useCreateCandidate } from '../hooks/useCreateCandidate'
import { useUpdateCandidate } from '../hooks/useUpdateCandidate'
import type { Candidate } from '../types'

interface CreateModalProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSuccess?: (candidate: Candidate) => void
}

interface EditModalProps extends CreateModalProps {
  candidate: Candidate
}

export function CreateCandidateModal({ open, onOpenChange, onSuccess }: CreateModalProps) {
  const { mutate, isPending, error } = useCreateCandidate()

  function handleSubmit(data: FormData) {
    mutate(data, {
      onSuccess: (created) => {
        onOpenChange(false)
        onSuccess?.(created)
      },
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg overflow-y-auto max-h-[90vh]">
        <DialogHeader>
          <DialogTitle className="text-lg">New candidate</DialogTitle>
          <DialogDescription>
            Add someone to your talent pipeline.
          </DialogDescription>
        </DialogHeader>
        <CandidateForm
          mode="create"
          isPending={isPending}
          error={error instanceof ApiError ? error : null}
          onSubmit={handleSubmit}
          onCancel={() => onOpenChange(false)}
        />
      </DialogContent>
    </Dialog>
  )
}

export function EditCandidateModal({ open, onOpenChange, candidate, onSuccess }: EditModalProps) {
  const { mutate, isPending, error } = useUpdateCandidate(candidate.id)

  function handleSubmit(data: FormData) {
    mutate(data, {
      onSuccess: (updated) => {
        onOpenChange(false)
        onSuccess?.(updated)
      },
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg overflow-y-auto max-h-[90vh]">
        <DialogHeader>
          <DialogTitle className="text-lg">Edit candidate</DialogTitle>
          <DialogDescription>
            Update {candidate.first_name}'s information.
          </DialogDescription>
        </DialogHeader>
        <CandidateForm
          mode="edit"
          defaultCandidate={candidate}
          isPending={isPending}
          error={error instanceof ApiError ? error : null}
          onSubmit={handleSubmit}
          onCancel={() => onOpenChange(false)}
        />
      </DialogContent>
    </Dialog>
  )
}
