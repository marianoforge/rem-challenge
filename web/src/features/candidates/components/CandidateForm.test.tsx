import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { ApiError } from '@/lib/http'
import { CandidateForm } from './CandidateForm'

function setup(overrides: Partial<React.ComponentProps<typeof CandidateForm>> = {}) {
  const onSubmit = vi.fn()
  const onCancel = vi.fn()
  render(
    <CandidateForm
      mode="create"
      isPending={false}
      error={null}
      onSubmit={onSubmit}
      onCancel={onCancel}
      {...overrides}
    />,
  )
  return { onSubmit, onCancel }
}

describe('CandidateForm', () => {
  it('shows validation errors when submitting empty in create mode', async () => {
    const { onSubmit } = setup()

    await userEvent.click(screen.getByRole('button', { name: /create/i }))

    expect(await screen.findByText(/first name is required/i)).toBeInTheDocument()
    expect(screen.getByText(/last name is required/i)).toBeInTheDocument()
    expect(screen.getByText(/email is required/i)).toBeInTheDocument()
    expect(screen.getByText(/phone number is required/i)).toBeInTheDocument()
    expect(screen.getByText(/please select a profile picture/i)).toBeInTheDocument()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('submits a valid FormData payload', async () => {
    const { onSubmit } = setup()

    await userEvent.type(screen.getByLabelText(/first name/i), 'Jane')
    await userEvent.type(screen.getByLabelText(/last name/i), 'Doe')
    await userEvent.type(screen.getByLabelText(/email/i), 'jane@example.com')
    await userEvent.type(screen.getByLabelText(/phone/i), '555-1111')

    const file = new File(['x'], 'avatar.jpg', { type: 'image/jpeg' })
    await userEvent.upload(screen.getByLabelText(/profile picture/i), file)

    await userEvent.click(screen.getByRole('button', { name: /create/i }))

    expect(onSubmit).toHaveBeenCalledTimes(1)
    const fd = onSubmit.mock.calls[0][0] as FormData
    expect(fd.get('first_name')).toBe('Jane')
    expect(fd.get('last_name')).toBe('Doe')
    expect(fd.get('email')).toBe('jane@example.com')
    expect(fd.get('phone')).toBe('555-1111')
    expect(fd.get('picture')).toBeInstanceOf(File)
  })

  it('maps server field errors onto inputs', async () => {
    setup({
      error: new ApiError(400, [
        { field: 'email', message: 'This email is already registered' },
      ]),
    })

    expect(
      await screen.findByText(/this email is already registered/i),
    ).toBeInTheDocument()
  })
})
