import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { listCandidates } from '../api'

export function useCandidates(page: number) {
  return useQuery({
    queryKey: ['candidates', page],
    queryFn: () => listCandidates(page),
    placeholderData: keepPreviousData,
  })
}
