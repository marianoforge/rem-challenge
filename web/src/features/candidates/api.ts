import { apiGet } from '@/lib/http'
import type { Candidate, CandidatesListData } from './types'

export function listCandidates(page: number): Promise<CandidatesListData> {
  return apiGet(`/candidates?page=${page}`)
}

export function getCandidate(id: number): Promise<Candidate> {
  return apiGet(`/candidates/${id}`)
}
