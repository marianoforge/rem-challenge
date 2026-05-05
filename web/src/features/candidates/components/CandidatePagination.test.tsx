import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { CandidatePagination } from './CandidatePagination'

describe('CandidatePagination', () => {
  it('does not render when there is a single page', () => {
    const { container } = render(
      <CandidatePagination
        pagination={{ page: 1, per_page: 25, total_pages: 1 }}
        onPageChange={() => {}}
      />,
    )
    expect(container).toBeEmptyDOMElement()
  })

  it('disables Previous on the first page', () => {
    render(
      <CandidatePagination
        pagination={{ page: 1, per_page: 25, total_pages: 3 }}
        onPageChange={() => {}}
      />,
    )
    expect(screen.getByRole('button', { name: /previous/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /next/i })).toBeEnabled()
  })

  it('disables Next on the last page', () => {
    render(
      <CandidatePagination
        pagination={{ page: 3, per_page: 25, total_pages: 3 }}
        onPageChange={() => {}}
      />,
    )
    expect(screen.getByRole('button', { name: /next/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /previous/i })).toBeEnabled()
  })

  it('calls onPageChange with the next page', async () => {
    const onPageChange = vi.fn()
    render(
      <CandidatePagination
        pagination={{ page: 2, per_page: 25, total_pages: 5 }}
        onPageChange={onPageChange}
      />,
    )

    await userEvent.click(screen.getByRole('button', { name: /next/i }))
    expect(onPageChange).toHaveBeenCalledWith(3)

    await userEvent.click(screen.getByRole('button', { name: /previous/i }))
    expect(onPageChange).toHaveBeenCalledWith(1)
  })
})
