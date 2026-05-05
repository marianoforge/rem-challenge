import { useState } from 'react'
import { toast } from 'sonner'
import { Mail, Pencil, Phone, Trash2 } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { EditCandidateModal } from './CandidateFormModal'
import { useDeleteCandidate } from '../hooks/useDeleteCandidate'
import type { Candidate } from '../types'

interface CandidateDetailModalProps {
  candidate: Candidate | null
  onOpenChange: (open: boolean) => void
  onUpdated?: (candidate: Candidate) => void
}

function initials(first: string, last: string) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase()
}

export function CandidateDetailModal({
  candidate,
  onOpenChange,
  onUpdated,
}: CandidateDetailModalProps) {
  const [editOpen, setEditOpen] = useState(false)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const { mutate: deleteMutate, isPending: isDeleting } = useDeleteCandidate()

  function handleDelete() {
    if (!candidate) return
    deleteMutate(candidate.id, {
      onSuccess: () => {
        toast.success(`${candidate.first_name} ${candidate.last_name} was deleted`)
        setConfirmOpen(false)
        onOpenChange(false)
      },
      onError: () => {
        toast.error('Could not delete candidate. Please try again.')
      },
    })
  }

  return (
    <>
      <Dialog
        open={candidate !== null && !editOpen && !confirmOpen}
        onOpenChange={onOpenChange}
      >
        <DialogContent
          className="sm:max-w-md p-0 overflow-hidden [&>[data-slot=dialog-close]]:text-white [&>[data-slot=dialog-close]]:hover:bg-white/20 [&>[data-slot=dialog-close]]:hover:text-white"
          showCloseButton
        >
          {candidate && (
            <>
              <DialogTitle className="sr-only">
                {candidate.first_name} {candidate.last_name}
              </DialogTitle>

              <div className="relative h-24 bg-gradient-to-br from-indigo-500 via-indigo-600 to-violet-600">
                <div className="absolute inset-0 bg-[radial-gradient(circle_at_30%_50%,rgba(255,255,255,0.15),transparent_60%)]" />
              </div>

              <div className="px-6 pb-6 -mt-12">
                <Avatar className="size-24 ring-4 ring-white shadow-md">
                  <AvatarImage
                    src={candidate.picture}
                    alt={`${candidate.first_name} ${candidate.last_name}`}
                  />
                  <AvatarFallback className="text-2xl bg-indigo-100 text-indigo-700 font-bold">
                    {initials(candidate.first_name, candidate.last_name)}
                  </AvatarFallback>
                </Avatar>

                <div className="mt-4">
                  <h3 className="text-xl font-bold text-slate-900">
                    {candidate.first_name} {candidate.last_name}
                  </h3>
                </div>

                <div className="mt-5 space-y-2.5 rounded-xl border border-slate-200 bg-slate-50 p-4">
                  <div className="flex items-center gap-3 text-sm">
                    <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-white shadow-sm">
                      <Mail className="size-4 text-indigo-600" />
                    </div>
                    <div className="min-w-0">
                      <p className="text-[11px] font-medium uppercase tracking-wider text-slate-500">
                        Email
                      </p>
                      <p className="truncate text-slate-900">{candidate.email}</p>
                    </div>
                  </div>
                  <div className="flex items-center gap-3 text-sm">
                    <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-white shadow-sm">
                      <Phone className="size-4 text-indigo-600" />
                    </div>
                    <div className="min-w-0">
                      <p className="text-[11px] font-medium uppercase tracking-wider text-slate-500">
                        Phone
                      </p>
                      <p className="truncate text-slate-900">{candidate.phone}</p>
                    </div>
                  </div>
                </div>

                {(candidate.skills ?? []).length > 0 && (
                  <div className="mt-5 space-y-2">
                    <p className="text-xs font-medium text-slate-500 uppercase tracking-wider">
                      Skills
                    </p>
                    <div className="flex flex-wrap gap-1.5">
                      {(candidate.skills ?? []).map((skill) => (
                        <Badge key={skill} variant="secondary">
                          {skill}
                        </Badge>
                      ))}
                    </div>
                  </div>
                )}

                <div className="mt-6 flex gap-2">
                  <Button
                    variant="outline"
                    className="flex-1"
                    onClick={() => setEditOpen(true)}
                  >
                    <Pencil className="size-4" />
                    Edit
                  </Button>
                  <Button
                    variant="destructive"
                    className="flex-1"
                    onClick={() => setConfirmOpen(true)}
                  >
                    <Trash2 className="size-4" />
                    Delete
                  </Button>
                </div>
              </div>
            </>
          )}
        </DialogContent>
      </Dialog>

      {candidate && (
        <EditCandidateModal
          open={editOpen}
          onOpenChange={setEditOpen}
          candidate={candidate}
          onSuccess={onUpdated}
        />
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
    </>
  )
}
