import { apiDelete, apiGet, apiPatch, apiPost } from '@/lib/http'
import type { Candidate, CandidatesListData } from './types'

export function listCandidates(page: number): Promise<CandidatesListData> {
  return apiGet(`/candidates?page=${page}`)
}

export function getCandidate(id: number): Promise<Candidate> {
  return apiGet(`/candidates/${id}`)
}

export function createCandidate(data: FormData): Promise<Candidate> {
  return apiPost('/candidates', data)
}

export function updateCandidate(id: number, data: FormData): Promise<Candidate> {
  return apiPatch(`/candidates/${id}`, data)
}

export function deleteCandidate(id: number): Promise<void> {
  return apiDelete(`/candidates/${id}`)
}
