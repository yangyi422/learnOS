import { request } from './http'

export interface SteamGame {
  app_id: number
  title: string
  achievement_count: number
  unlocked_count: number
  synced_at: string
}

export interface SteamAchievement {
  key: string
  name: string
  description: string
  hidden: boolean
  unlocked: boolean
  pinned: boolean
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
