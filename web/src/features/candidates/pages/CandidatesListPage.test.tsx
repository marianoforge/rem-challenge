import { describe, expect, it } from 'vitest'
import { http, HttpResponse } from 'msw'
import { screen, waitFor } from '@testing-library/react'
import { renderWithProviders } from '@/test/utils'
import { server } from '@/test/msw/server'
import { CandidatesListPage } from './CandidatesListPage'

describe('CandidatesListPage', () => {
  it('renders candidates from the API', async () => {
    renderWithProviders(<CandidatesListPage />)

    expect(await screen.findByText('Jane Doe')).toBeInTheDocument()
    expect(screen.getByText('john@example.com')).toBeInTheDocument()
  })

  it('shows the empty state when there are no candidates', async () => {
    server.use(
      http.get('/api/candidates', () =>
        HttpResponse.json({
          status: 200,
          data: {
            total: 0,
            candidates: [],
            pagination: { page: 1, per_page: 25, total_pages: 0 },
          },
        }),
      ),
    )

    renderWithProviders(<CandidatesListPage />)

    expect(await screen.findByText(/no candidates yet/i)).toBeInTheDocument()
  })

  it('shows an error message when the API fails', async () => {
    server.use(
      http.get('/api/candidates', () =>
        HttpResponse.json(
          { status: 500, errors: [{ message: 'boom' }] },
          { status: 500 },
        ),
      ),
    )

    renderWithProviders(<CandidatesListPage />)

    await waitFor(() => {
      expect(screen.getByText(/failed to load candidates/i)).toBeInTheDocument()
    })
  })
})
