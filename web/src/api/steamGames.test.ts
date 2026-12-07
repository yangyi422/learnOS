import { afterEach, expect, it, vi } from 'vitest'
import {
  steamGameCoverCandidates,
  steamGameDisplayTitle,
  updateSteamGameReview,
} from './steamGames'

afterEach(() => vi.unstubAllGlobals())

it('prefers custom title and orders cover candidates with CDN fallback', () => {
  expect(steamGameDisplayTitle({ title: 'Portal 2', custom_title: '  传送门 2  ' })).toBe('传送门 2')
  expect(steamGameDisplayTitle({ title: 'Portal 2', custom_title: '   ' })).toBe('Portal 2')

  const fallback = steamGameCoverCandidates({ app_id: 620 })
  expect(fallback).toEqual([
    { url: 'https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/620/library_600x900.jpg', isHeader: false },
    { url: 'https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/620/header.jpg', isHeader: true },
  ])
})

it('sends PUT review payload with nullable rating and notes', async () => {
  // http.ts 现在按文本读取响应体再解析 JSON，mock 需要同时提供 text()。
  const body = { data: { app_id: 620, rating: 9, notes: '神作' } }
  const fetch = vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    text: async () => JSON.stringify(body),
    json: async () => body,
  })
  vi.stubGlobal('fetch', fetch)
  const controller = new AbortController()

  const saved = await updateSteamGameReview(620, { rating: 9, notes: '神作' }, controller.signal)
  expect(saved.rating).toBe(9)
  expect(fetch.mock.calls[0]?.[0]).toBe('/api/v1/library/steam-games/620/review')
  expect(fetch.mock.calls[0]?.[1].method).toBe('PUT')
  expect(JSON.parse(fetch.mock.calls[0]?.[1].body)).toEqual({ rating: 9, notes: '神作' })

  await updateSteamGameReview(620, { rating: null, notes: '' }, controller.signal)
  expect(JSON.parse(fetch.mock.calls[1]?.[1].body)).toEqual({ rating: null, notes: '' })
})
