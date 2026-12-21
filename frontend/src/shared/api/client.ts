import type { ErrorCode, ErrorResponse } from './types'
import { getToken } from './token'

export class ApiError extends Error {
  readonly status: number
  readonly code: ErrorCode | string

  constructor(status: number, code: ErrorCode | string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

const UNAUTHORIZED_EVENT = 'searchive:unauthorized'

export function onUnauthorized(listener: () => void): () => void {
  window.addEventListener(UNAUTHORIZED_EVENT, listener)
  return () => window.removeEventListener(UNAUTHORIZED_EVENT, listener)
}

function emitUnauthorized(): void {
  window.dispatchEvent(new Event(UNAUTHORIZED_EVENT))
}

export function buildQuery(params: Record<string, string | number | boolean | undefined | null>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === null || value === '') continue
    search.set(key, String(value))
  }
  const qs = search.toString()
  return qs ? `?${qs}` : ''
}

async function parseError(response: Response): Promise<ApiError> {
  let code: ErrorCode | string = 'INTERNAL_ERROR'
  let message = `Ошибка ${response.status}`
  try {
    const body = (await response.json()) as ErrorResponse
    if (body?.error) {
      code = body.error.code
      message = body.error.message || message
    }
  } catch {
    void 0
  }
  return new ApiError(response.status, code, message)
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {}
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`
  let payload: string | undefined
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  const response = await fetch(path, {
    method,
    headers,
    body: payload,
    credentials: 'include',
  })
  if (response.status === 401 && !path.startsWith('/api/auth/')) {
    emitUnauthorized()
  }
  if (!response.ok) {
    throw await parseError(response)
  }
  if (response.status === 204) {
    return undefined as T
  }
  const text = await response.text()
  return (text ? JSON.parse(text) : undefined) as T
}

export const api = {
  get: <T>(path: string, params?: Record<string, string | number | boolean | undefined | null>) =>
    request<T>('GET', path + buildQuery(params ?? {})),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  del: <T>(path: string, params?: Record<string, string | number | boolean | undefined | null>) =>
    request<T>('DELETE', path + buildQuery(params ?? {})),
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error) return error.message
  return 'Неизвестная ошибка'
}