import { http, HttpResponse } from 'msw'
import type { Candidate, CandidatesListData } from '@/features/candidates/types'

const BASE = '/api'

export const sampleCandidates: Candidate[] = [
  {
    id: 1,
    first_name: 'Jane',
    last_name: 'Doe',
    email: 'jane@example.com',
    phone: '555-1111',
    picture: 'http://localhost:8080/uploads/jane.jpg',
    skills: ['React', 'TypeScript'],
  },
  {
    id: 2,
    first_name: 'John',
    last_name: 'Smith',
    email: 'john@example.com',
    phone: '555-2222',
    picture: 'http://localhost:8080/uploads/john.jpg',
    skills: ['Go'],
  },
]

export const handlers = [
  http.get(`${BASE}/candidates`, () => {
    const data: CandidatesListData = {
      total: sampleCandidates.length,
      candidates: sampleCandidates,
      pagination: { page: 1, per_page: 25, total_pages: 1 },
    }
    return HttpResponse.json({ status: 200, data })
  }),
]
