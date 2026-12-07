import { APIRequestError, request } from './http'

const root = '/api/v1/library/media'

// 统一走 http.ts 的 request()：401 跳转登录、错误码与连接失败提示都复用既有语义。
function mediaFailure(cause: unknown, fallback: string): Error {
  if (cause instanceof APIRequestError) {
    // 连接失败保留 http.ts 的提示；后端给了语义化错误码时透出后端文案。
    if (cause.code === 'NETWORK_ERROR') return cause
    if (!cause.code.startsWith('HTTP_') && !cause.message.startsWith('请求失败：HTTP')) return cause
    return new APIRequestError({ code: cause.code, message: fallback, retryable: cause.retryable }, cause.status)
  }
  return cause instanceof Error ? cause : new Error(fallback)
}

// 删除是写操作：401 与 404 各有处置文案，不能退化成通用失败提示。
function deleteFailure(cause: unknown): Error {
  if (cause instanceof APIRequestError && cause.status === 401) {
    return new APIRequestError({ code: cause.code, message: '登录已失效，请重新登录后再删除。', retryable: cause.retryable }, cause.status)
  }
  if (cause instanceof APIRequestError && cause.status === 404) {
    return new APIRequestError({ code: cause.code, message: '部分媒体记录已不存在或不可删除，请刷新后重选。', retryable: cause.retryable }, cause.status)
  }
  return mediaFailure(cause, '媒体删除失败，请重试。')
}

export interface MediaItem {
  external_id?: string
  file_path?: string
  unavailable?: boolean
  id: number
  Type: string
  Title: string
  Source: string
  Description?: string
  Authors?: string[]
  Genres?: string[]
  Tags?: string[]
  Year?: number
  Rating?: number
  cover_id?: string
  favorite?: boolean
  notes?: string
  updated_at?: string
  // 剧集字段：电影、电视剧、电子书为空。
  series_external_id?: string
  season_external_id?: string
  season_number?: number
  episode_number?: number
  premiere_date?: string
  runtime_seconds?: number
}

export interface MediaPage {
  items: MediaItem[]
  total: number
}

export const MEDIA_PREVIEW_LIMIT = 6
export const mediaSectionKinds = ['movie', 'series'] as const
export type MediaSectionKind = (typeof mediaSectionKinds)[number]

export const mediaCoverURL = (coverId: string) => `/api/v1/library/images/${encodeURIComponent(coverId)}?variant=card-v1`

export async function listMedia(query: { q?: string; type?: string; source?: string; page?: number; showR18?: boolean } = {}): Promise<MediaPage> {
  const params = new URLSearchParams({
    q: query.q ?? '',
    type: query.type ?? '',
    source: query.source ?? '',
    page: String(query.page ?? 1),
    show_r18: String(query.showR18 ?? false),
  })
  try {
    const payload = await request<{ data?: { items?: MediaItem[]; total?: number } }>(root + '?' + params)
    const data = payload?.data ?? {}
    return { items: Array.isArray(data.items) ? data.items : [], total: Number(data.total ?? 0) }
  } catch (cause) {
    throw mediaFailure(cause, '媒体读取失败，请重试。')
  }
}

export type MediaDeleteKind = 'movie' | 'series'

export async function deleteMedia(ids: number[], type: MediaDeleteKind = 'movie'): Promise<number> {
  let deleted: number
  try {
    const payload = await request<{ data?: { deleted?: number } }>(root + '/batch-delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids, type }),
    })
    deleted = Number(payload?.data?.deleted ?? Number.NaN)
  } catch (cause) {
    throw deleteFailure(cause)
  }
  if (!Number.isFinite(deleted) || deleted !== ids.length) throw new Error('删除响应异常，请刷新列表确认结果。')
  return deleted
}

export interface MediaOverview {
  total: number
  counts: Partial<Record<MediaSectionKind, number>>
  recent: MediaItem[]
  previews: Partial<Record<MediaSectionKind, MediaItem[]>>
  // 任一请求失败时置位：调用方降级展示，不把统计当 0。
  partial: boolean
}

// 复用现有 /library/media 接口聚合概览：每种类型一次请求就同时拿到数量与预览，不新增后端能力。
export async function loadMediaOverview(): Promise<MediaOverview> {
  const [all, ...perKind] = await Promise.allSettled([
    listMedia({ page: 1 }),
    ...mediaSectionKinds.map(type => listMedia({ type, page: 1 })),
  ])
  const counts: Partial<Record<MediaSectionKind, number>> = {}
  const previews: Partial<Record<MediaSectionKind, MediaItem[]>> = {}
  let partial = false
  perKind.forEach((result, index) => {
    const kind = mediaSectionKinds[index]!
    if (result.status === 'fulfilled') {
      counts[kind] = result.value.total
      previews[kind] = result.value.items.slice(0, MEDIA_PREVIEW_LIMIT)
      return
    }
    partial = true
  })
  let recent: MediaItem[] = []
  let total = 0
  if (all.status === 'fulfilled') {
    recent = all.value.items.slice(0, MEDIA_PREVIEW_LIMIT)
    total = all.value.total
  } else {
    partial = true
    total = Object.values(counts).reduce<number>((sum, value) => sum + (value ?? 0), 0)
  }
  return { total, counts, recent, previews, partial }
}
export interface MediaSeason {
  season_number: number
  season_external_id?: string
  episodes: number
}

export interface SeriesDetail {
  series: MediaItem
  seasons: MediaSeason[]
  episode_count: number
}

// 剧集详情与分集列表都只读，沿用现有认证与媒体错误文案。
export async function loadSeriesDetail(externalId: string, showR18 = false): Promise<SeriesDetail> {
  const params = new URLSearchParams({ show_r18: String(showR18) })
  try {
    const payload = await request<{ data?: { series?: MediaItem; seasons?: MediaSeason[]; episode_count?: number } }>(
      `${root}/series/${encodeURIComponent(externalId)}?` + params,
    )
    const data = payload?.data ?? {}
    if (!data.series) throw new Error('剧集数据不完整。')
    return {
      series: data.series,
      seasons: Array.isArray(data.seasons) ? data.seasons : [],
      episode_count: Number(data.episode_count ?? 0),
    }
  } catch (cause) {
    if (cause instanceof APIRequestError && cause.status === 404) throw new MediaNotFoundError('这部剧集不在资料库中')
    throw mediaFailure(cause, '剧集读取失败，请重试。')
  }
}

export async function loadSeriesEpisodes(externalId: string, season?: number, showR18 = false): Promise<MediaItem[]> {
  const params = new URLSearchParams({ show_r18: String(showR18) })
  if (typeof season === 'number') params.set('season', String(season))
  try {
    const payload = await request<{ data?: { items?: MediaItem[] } }>(
      `${root}/series/${encodeURIComponent(externalId)}/episodes?` + params,
    )
    const items = payload?.data?.items
    return Array.isArray(items) ? items : []
  } catch (cause) {
    if (cause instanceof APIRequestError && cause.status === 404) throw new MediaNotFoundError('这部剧集不在资料库中')
    throw mediaFailure(cause, '分集读取失败，请重试。')
  }
}

export class MediaNotFoundError extends Error {}

export function mediaPlayerURL(item?: MediaItem | null): string {
  if (!item || item.unavailable) return ''
  if (item.Source === 'mediascraper') {
    return item.file_path ? 'lifeos-player://local?path=' + encodeURIComponent(item.file_path) : ''
  }
  return item.external_id ? 'lifeos-player://play?itemId=' + encodeURIComponent(item.external_id) : ''
}
