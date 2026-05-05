export type FieldError = {
  field?: string
  message: string
}

export class ApiError extends Error {
  readonly status: number
  readonly errors: FieldError[]

  constructor(status: number, errors: FieldError[]) {
    super(errors.map((e) => e.message).join(', '))
    this.status = status
    this.errors = errors
  }
}

const API_BASE = (import.meta.env.VITE_API_URL as string | undefined) || '/api'

async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, init)

  if (res.status === 204) {
    return undefined as T
  }

  const json = (await res.json()) as { status: number; data?: T; errors?: FieldError[] }

  if (!res.ok || json.errors) {
    throw new ApiError(json.status, json.errors ?? [{ message: 'Unknown error' }])
  }

  return json.data as T
}

export async function apiGet<T>(path: string): Promise<T> {
  return apiFetch<T>(path)
}

export async function apiPost<T>(path: string, body: FormData | object): Promise<T> {
  const init: RequestInit =
    body instanceof FormData
      ? { method: 'POST', body }
      : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
  return apiFetch<T>(path, init)
}

export async function apiPatch<T>(path: string, body: FormData | object): Promise<T> {
  const init: RequestInit =
    body instanceof FormData
      ? { method: 'PATCH', body }
      : { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
  return apiFetch<T>(path, init)
}

export async function apiDelete(path: string): Promise<void> {
  return apiFetch<void>(path, { method: 'DELETE' })
}
