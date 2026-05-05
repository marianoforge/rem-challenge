import { useMutation, useQueryClient } from '@tanstack/react-query'
import { updateCandidate } from '../api'
import type { Candidate } from '../types'

export function useUpdateCandidate(id: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: FormData) => updateCandidate(id, data),
    onSuccess: (updated: Candidate) => {
      void queryClient.invalidateQueries({ queryKey: ['candidates', 'list'] })
      queryClient.setQueryData(['candidates', 'detail', id], updated)
    },
  })
}
