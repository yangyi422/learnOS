import { request } from './http'

export interface SteamGame {
  app_id: number
  title: string
  cover_url?: string
  header_url?: string
  custom_title?: string
  custom_cover_url?: string
  rating?: number | null
  notes?: string
  notes_updated_at?: string | null
  achievement_count: number
  unlocked_count: number
  synced_at: string
}

export interface SteamAchievement {
  key: string
  name: string
  description: string
  icon_url?: string
  icon_gray_url?: string
  hidden: boolean
  unlocked: boolean
  unlocked_at?: string | null
  global_percent?: number | null
  pinned: boolean
}

export function steamGameDisplayTitle(game: Pick<SteamGame, 'title' | 'custom_title'>) {
  return game.custom_title?.trim() || game.title
}

export interface SteamCoverCandidate {
  url: string
  isHeader: boolean
}

export function steamGameCoverCandidates(game: Pick<SteamGame, 'app_id' | 'cover_url' | 'header_url' | 'custom_cover_url'>): SteamCoverCandidate[] {
  const candidates: SteamCoverCandidate[] = []
  const seen = new Set<string>()
  const push = (url: string | undefined, isHeader: boolean) => {
    const trimmed = url?.trim()
    if (!trimmed || seen.has(trimmed)) return
    seen.add(trimmed)
    candidates.push({ url: trimmed, isHeader })
  }
  push(game.custom_cover_url, false)
  push(game.cover_url, false)
  push(game.header_url, true)
  if (candidates.length === 0) {
    push(`https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/${game.app_id}/library_600x900.jpg`, false)
    push(`https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/${game.app_id}/header.jpg`, true)
  }
  return candidates
}

export interface SteamGameDetail extends SteamGame {
  achievements: SteamAchievement[]
}

export interface SteamConfiguration {
  configured: boolean
  configuration_source: 'none' | 'environment' | 'page'
}

export interface SteamCatalog extends SteamConfiguration {
  games: SteamGame[]
}

export interface SteamSearchResult {
  app_id: number
  title: string
}

const root = '/api/v1/library/steam-games'

export async function listSteamGames(signal: AbortSignal) {
  return (await request<{ data: SteamCatalog }>(root, { signal })).data
}

export async function saveSteamConfiguration(steam_id64: string, api_key: string, signal: AbortSignal) {
  return (await request<{ data: SteamConfiguration }>(`${root}/configuration`, {
    method: 'PUT', body: JSON.stringify({ steam_id64, api_key }), signal,
  })).data
}

export async function clearSteamConfiguration(signal: AbortSignal) {
  return (await request<{ data: SteamConfiguration }>(`${root}/configuration`, { method: 'DELETE', signal })).data
}

export async function searchSteamGames(query: string, signal: AbortSignal) {
  return (await request<{ data: SteamSearchResult[] }>(`${root}/search`, {
    method: 'POST', body: JSON.stringify({ query }), signal,
  })).data
}

export async function getSteamGame(appId: number, signal: AbortSignal) {
  return (await request<{ data: SteamGameDetail }>(`${root}/${appId}`, { signal })).data
}

export async function addSteamGame(game: string, signal: AbortSignal) {
  return (await request<{ data: SteamGameDetail }>(root, { method: 'POST', body: JSON.stringify({ game }), signal })).data
}

export async function syncSteamGame(appId: number, signal: AbortSignal) {
  return (await request<{ data: SteamGameDetail }>(`${root}/${appId}/sync`, { method: 'POST', signal })).data
}

export async function pinSteamAchievement(appId: number, key: string, pinned: boolean, signal: AbortSignal) {
  return request(`${root}/${appId}/pin`, { method: 'PATCH', body: JSON.stringify({ key, pinned }), signal })
}

export async function updateSteamGame(
  appId: number,
  payload: { custom_title: string; custom_cover_url: string },
  signal: AbortSignal,
) {
  return (await request<{ data: SteamGame }>(`${root}/${appId}`, {
    method: 'PATCH', body: JSON.stringify(payload), signal,
  })).data
}

export async function updateSteamGameReview(
  appId: number,
  payload: { rating: number | null; notes: string },
  signal: AbortSignal,
) {
  return (await request<{ data: SteamGame }>(`${root}/${appId}/review`, {
    method: 'PUT', body: JSON.stringify(payload), signal,
  })).data
}

export async function deleteSteamGame(appId: number, signal: AbortSignal) {
  return request<{ data: { deleted: boolean } }>(`${root}/${appId}`, {
    method: 'DELETE', signal,
  })
}
