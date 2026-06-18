import { ApiError, type ApiErrorBody } from '@/types'
import { asArray } from '@/lib/array'

const BASE = '/api'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const isForm = options?.body instanceof FormData
  const res = await fetch(BASE + path, {
    credentials: 'include',
    headers: isForm
      ? options?.headers
      : { 'Content-Type': 'application/json', ...options?.headers },
    ...options,
  })

  if (res.status === 204) {
    return {} as T
  }

  let data: unknown = null
  const text = await res.text()
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }

  if (!res.ok) {
    const body = data as ApiErrorBody | null
    const message = body?.error?.message ?? 'Request failed'
    const code = body?.error?.code ?? 'UNKNOWN'
    const visibility = res.headers.get('X-Visibility') ?? undefined
    throw new ApiError(message, code, res.status, visibility)
  }

  return data as T
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  getList: <T>(path: string) => request<T[] | null>(path).then(asArray),
  post: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: 'POST',
      body: body !== undefined ? JSON.stringify(body) : undefined,
    }),
  put: <T>(path: string, body?: unknown) =>
    request<T>(path, {
      method: 'PUT',
      body: body !== undefined ? JSON.stringify(body) : undefined,
    }),
  del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
  upload: async (file: File, prefix: 'author' | 'admin' = 'author') => {
    const form = new FormData()
    form.append('file', file)
    return request<{ id: number; url: string; mime_type: string; size: number }>(
      `/${prefix}/media/upload`,
      { method: 'POST', body: form },
    )
  },
}
