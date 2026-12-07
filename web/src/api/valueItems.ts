import { request } from './http'
import { localCalendarDate } from '@/utils/projectTasks'
export interface ValueItemInput { name: string; category: string; purchase_price_minor: string; purchase_date: string; icon: string; note: string; version?: number; expected_lifetime?: number | null }
export type ValueLifecycleType = 'purchase' | 'maintenance' | 'accessory' | 'pause' | 'resume' | 'sold' | 'retired'
export interface ValueItemEvent { id: number; item_id: number; sequence: number; type: ValueLifecycleType; occurred_on: string; amount_minor?: string; note: string; created_at: string }
export interface ValueItem extends ValueItemInput { id: number; status: 'active' | 'paused' | 'sold' | 'retired'; version: number; used_days: number; daily_cost_minor: string; expected_days?: number | null; target_daily_cost_minor?: string | null; progress_percent?: number | null; events?: ValueItemEvent[]; legacy_status_baseline?: boolean; projections: { years: number; date: string; used_days: number; daily_cost_minor: string }[] }
export interface ValueStatistics { active_count: number; total_purchase_minor: string; total_daily_cost_minor: string; categories: { name: string; count: number; purchase_minor: string; daily_cost_minor: string }[] }
export interface ValuePage { items: ValueItem[]; total: number; page: number; page_size: number }
async function data<T>(path: string, params = new URLSearchParams(), init?: RequestInit) {
  params.set('date', localCalendarDate())
  return (await request<{ data: T }>(`/api/v1/value-items${path}?${params}`, init)).data
}
export const listValueItems = (params: URLSearchParams) => data<ValuePage>('', params)
export const valueStatistics = () => data<ValueStatistics>('/statistics')
export const getValueItem = (id: number) => data<ValueItem>(`/${id}`)
export const saveValueItem = (id: number | undefined, input: ValueItemInput) => data<ValueItem>(id ? `/${id}` : '', undefined, { method: id ? 'PUT' : 'POST', body: JSON.stringify(input) })
export const deleteValueItem = (item: ValueItem) => data<{ deleted: boolean }>(`/${item.id}`, new URLSearchParams({ version: String(item.version) }), { method: 'DELETE' })
export const transitionValueItem = (item: ValueItem, type: ValueLifecycleType, note: string) => data<ValueItem>(`/${item.id}/lifecycle`, undefined, { method: 'POST', body: JSON.stringify({ type, note, version: item.version }) })
