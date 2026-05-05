import { useMutation, useQueryClient } from '@tanstack/react-query'
import { deleteCandidate } from '../api'

export function useDeleteCandidate() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deleteCandidate,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['candidates', 'list'] })
    },
  })
}
