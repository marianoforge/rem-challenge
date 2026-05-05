import { Link } from 'react-router-dom'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import type { Candidate } from '../types'

interface CandidateCardProps {
  candidate: Candidate
}

function initials(first: string, last: string) {
  return `${first[0] ?? ''}${last[0] ?? ''}`.toUpperCase()
}

export function CandidateCard({ candidate }: CandidateCardProps) {
  const { first_name, last_name, email, phone, picture, skills } = candidate

  return (
    <Link
      to={`/candidates/${candidate.id}`}
      className="flex flex-col gap-4 rounded-xl border bg-card p-5 shadow-sm transition-shadow hover:shadow-md"
    >
      <div className="flex items-center gap-3">
        <Avatar className="size-12">
          <AvatarImage src={picture} alt={`${first_name} ${last_name}`} />
          <AvatarFallback>{initials(first_name, last_name)}</AvatarFallback>
        </Avatar>
        <div className="min-w-0">
          <p className="truncate font-semibold">
            {first_name} {last_name}
          </p>
          <p className="truncate text-sm text-muted-foreground">{email}</p>
        </div>
      </div>

      <p className="text-sm text-muted-foreground">{phone}</p>

      {skills.length > 0 && (
        <div className="flex flex-wrap gap-1">
          {skills.map((skill) => (
            <Badge key={skill} variant="secondary" className="text-xs">
              {skill}
            </Badge>
          ))}
        </div>
      )}
    </Link>
  )
}
