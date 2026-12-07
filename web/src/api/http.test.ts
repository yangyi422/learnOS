import { afterEach, describe, expect, it, vi } from 'vitest'
import { APIRequestError, request } from './http'

describe('request lifecycle errors', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('keeps lifecycle cancellation distinct from a network failure', async () => {
    const cancellation = new DOMException('aborted', 'AbortError')
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(cancellation))
    await expect(request('/api/v1/test')).rejects.toBe(cancellation)
  })

  it('maps an actual fetch failure to a retryable network error', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('socket closed')))
    await expect(request('/api/v1/test')).rejects.toMatchObject<Partial<APIRequestError>>({
      code: 'NETWORK_ERROR',
      retryable: true,
    })
  })
})

describe('request success payloads', () => {
  afterEach(() => vi.unstubAllGlobals())

  function stubResponse(init: { ok?: boolean; status?: number; body?: string }) {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: init.ok ?? true,
      status: init.status ?? 200,
      text: async () => init.body ?? '',
    }))
  }

  it('parses a JSON body', async () => {
    stubResponse({ body: '{"data":{"id":7}}' })
    await expect(request<{ data: { id: number } }>('/api/v1/test')).resolves.toEqual({ data: { id: 7 } })
  })

  // logout 与设置用户状态返回 204；曾经无条件 response.json() 会抛 SyntaxError，
  // 调用方拿不到 APIRequestError，界面显示原始英文 JS 错误并且不会刷新列表。
  it('treats 204 as a successful empty result', async () => {
    stubResponse({ status: 204 })
    await expect(request('/api/v1/auth/logout', { method: 'POST' })).resolves.toBeUndefined()
  })

  it('treats an empty 200 body as a successful empty result', async () => {
    stubResponse({ body: '' })
    await expect(request('/api/v1/test')).resolves.toBeUndefined()
  })

  it('translates a non-JSON 2xx body into a retryable APIRequestError', async () => {
    stubResponse({ body: '<html>502 Bad Gateway</html>' })
    await expect(request('/api/v1/test')).rejects.toMatchObject<Partial<APIRequestError>>({
      code: 'INVALID_RESPONSE',
      retryable: true,
    })
  })
})
