import { useQuery } from '@tanstack/react-query'
import { getCandidate } from '../api'

export function useCandidate(id: number) {
  return useQuery({
    queryKey: ['candidates', id],
    queryFn: () => getCandidate(id),
    enabled: id > 0,
  })
}
