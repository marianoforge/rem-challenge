export type Candidate = {
  id: number
  first_name: string
  last_name: string
  email: string
  phone: string
  picture: string
  skills: string[]
}

export type Pagination = {
  page: number
  per_page: number
  total_pages: number
}

export type CandidatesListData = {
  total: number
  candidates: Candidate[]
  pagination: Pagination
}
