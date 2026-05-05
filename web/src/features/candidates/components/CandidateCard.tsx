import { Mail, Phone } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import type { Candidate } from '../types'

interface CandidateCardProps {
  candidate: Candidate
  onClick: () => void
}

function initials(first: string, last: string) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase()
}

export function CandidateCard({ candidate, onClick }: CandidateCardProps) {
  const { first_name, last_name, email, phone, picture, skills } = candidate
  const visibleSkills = skills?.slice(0, 3) ?? []
  const hiddenCount = (skills?.length ?? 0) - visibleSkills.length

  return (
    <button
      type="button"
      onClick={onClick}
      className="group relative flex w-full flex-col gap-4 overflow-hidden rounded-2xl border border-slate-200 bg-white p-0 text-left shadow-sm transition-all hover:-translate-y-0.5 hover:shadow-lg hover:border-indigo-300"
    >
      <div className="h-14 bg-gradient-to-br from-indigo-500/10 via-indigo-500/5 to-violet-500/10" />

      <div className="-mt-10 flex flex-col gap-4 px-5 pb-5">
        <Avatar className="size-16 ring-4 ring-white shadow-sm">
          <AvatarImage src={picture} alt={`${first_name} ${last_name}`} />
          <AvatarFallback className="bg-indigo-100 text-indigo-700 font-semibold text-base">
            {initials(first_name, last_name)}
          </AvatarFallback>
        </Avatar>

        <div>
          <p className="font-semibold text-slate-900 group-hover:text-indigo-700 transition-colors">
            {first_name} {last_name}
          </p>
          <div className="mt-2 space-y-1 text-sm text-slate-600">
            <div className="flex items-center gap-2">
              <Mail className="size-3.5 shrink-0 text-slate-400" />
              <span className="truncate">{email}</span>
            </div>
            <div className="flex items-center gap-2">
              <Phone className="size-3.5 shrink-0 text-slate-400" />
              <span>{phone}</span>
            </div>
          </div>
        </div>

        {visibleSkills.length > 0 && (
          <div className="flex flex-wrap gap-1.5">
            {visibleSkills.map((skill) => (
              <Badge key={skill} variant="secondary" className="text-xs">
                {skill}
              </Badge>
            ))}
            {hiddenCount > 0 && (
              <Badge variant="secondary" className="text-xs bg-slate-100">
                +{hiddenCount}
              </Badge>
            )}
          </div>
        )}
      </div>
    </button>
  )
}
