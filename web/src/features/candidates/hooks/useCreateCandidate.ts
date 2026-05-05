import { useMutation, useQueryClient } from '@tanstack/react-query'
import { createCandidate } from '../api'

export function useCreateCandidate() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: createCandidate,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['candidates', 'list'] })
    },
  })
}
