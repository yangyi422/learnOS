import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deleteMedia } from './media'

// 401 在浏览器里会跳转 /login；Node 测试环境没有 window，这里补一个可观测的替身。
beforeEach(() => {
  vi.stubGlobal('window', { location: { pathname: '/explore/library', assign: vi.fn() } })
})
afterEach(() => vi.unstubAllGlobals())

describe('media batch deletion', () => {
  it('sends explicit IDs and defaults to movies, requiring the complete count', async () => {
    const fetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: { deleted: 2 } })))
    vi.stubGlobal('fetch', fetch)
    await expect(deleteMedia([4, 9])).resolves.toBe(2)
    expect(fetch).toHaveBeenCalledWith('/api/v1/library/media/batch-delete', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{"ids":[4,9],"type":"movie"}',
    })
    fetch.mockResolvedValue(new Response(JSON.stringify({ data: { deleted: 1 } })))
    await expect(deleteMedia([4, 9])).rejects.toThrow('删除响应异常')
  })

  it.each(['movie', 'series'] as const)('sends the selected %s category', async type => {
    const fetch = vi.fn().mockResolvedValue(new Response(JSON.stringify({ data: { deleted: 1 } })))
    vi.stubGlobal('fetch', fetch)
    await expect(deleteMedia([3], type)).resolves.toBe(1)
    expect(fetch).toHaveBeenCalledWith('/api/v1/library/media/batch-delete', expect.objectContaining({
      body: JSON.stringify({ ids: [3], type }),
    }))
  })

  it.each([[401, '登录已失效'], [404, '刷新后重选'], [500, '媒体删除失败']])('reports HTTP %s without leaking internal errors', async (status, message) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private database stack', { status: Number(status) })))
    await expect(deleteMedia([4])).rejects.toThrow(String(message))
  })

  it('asks the browser to return to the login page when the session expired', async () => {
    const assign = vi.fn()
    vi.stubGlobal('window', { location: { pathname: '/explore/library', assign } })
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('expired', { status: 401 })))
    await expect(deleteMedia([4])).rejects.toThrow('登录已失效')
    expect(assign).toHaveBeenCalledWith('/login')
  })

  it('keeps the connection failure hint from the shared http client', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('failed to fetch')))
    await expect(deleteMedia([4])).rejects.toThrow('无法连接 LearnOS 服务')
  })
})
