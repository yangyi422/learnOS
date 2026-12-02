import { request } from './http'

export interface PeriodCycle {
  id: number
  start_date: string
  end_date: string
  flow_level: '' | 'light' | 'normal' | 'heavy'
  pain_level: '' | 'none' | 'mild' | 'moderate' | 'severe'
  note: string
  created_at: string
  updated_at: string
}

export interface PeriodSetting {
  id: number
  default_cycle_days: number
  default_duration_days: number
  remind_advance_days: number
  show_built_in_holidays: boolean
}

export interface DateSpan {
  start_date: string
  end_date: string
}

export interface PeriodSpan {
  id: number
  start_date: string
  end_date: string
  ongoing: boolean
  flow_level?: string
  pain_level?: string
  note?: string
}

export interface PeriodSummary {
  avg_cycle_days: number
  avg_duration_days: number
  based_on_cycles: number
  ongoing: boolean
  ongoing_cycle_id?: number
  ongoing_start_date?: string
  ongoing_day_number?: number
  last_start_date?: string
  predicted_start?: string
  predicted_end?: string
  days_until_next?: number
  predicted_windows: DateSpan[]
  actual_windows: PeriodSpan[]
}

export interface IntimacyLog {
  id: number
  occurred_on: string
  count: number
  protection: '' | 'condom' | 'pill' | 'none' | 'other'
  note: string
}

export interface IntimacyStats {
  month_count: number
  year_count: number
  days_since_last?: number
  last_date?: string
}

export interface SpecialDate {
  id: number
  title: string
  kind: 'birthday' | 'anniversary' | 'holiday'
  calendar_type: 'solar' | 'lunar'
  month: number
  day: number
  start_year: number
  remind_advance_days: number
  note: string
}

export interface CalendarOccurrence {
  key: string
  source_id?: number
  built_in: boolean
  date: string
  title: string
  badge_label?: string
  kind: 'birthday' | 'anniversary' | 'holiday' | 'couple'
  calendar_type: 'solar' | 'lunar'
  note?: string
}

export interface CalendarDayMeta {
  date: string
  lunar_label: string
}

export interface CalendarReminder {
  key: string
  kind: 'period' | 'birthday' | 'anniversary' | 'holiday' | 'couple'
  date: string
  days_until: number
  title: string
  subtitle: string
}

export interface CalendarMonthView {
  month: string
  today: string
  setting: PeriodSetting
  days: CalendarDayMeta[]
  period: PeriodSummary
  cycles: PeriodCycle[]
  intimacy: IntimacyLog[]
  intimacy_stats: IntimacyStats
  special_dates: SpecialDate[]
  occurrences: CalendarOccurrence[]
  reminders: CalendarReminder[]
}

type CalendarMonthResponse = Omit<CalendarMonthView, 'intimacy' | 'occurrences' | 'reminders'> & {
  intimacy: IntimacyLog[] | null
  occurrences: CalendarOccurrence[] | null
  reminders: CalendarReminder[] | null
}

interface Data<T> {
  data: T
}

export async function getLifeCalendarMonth(month: string, today: string, signal?: AbortSignal): Promise<CalendarMonthView> {
  const params = new URLSearchParams({ month, today })
  const { data } = await request<Data<CalendarMonthResponse>>(`/api/v1/life/calendar?${params.toString()}`, { signal })
  return { ...data, intimacy: data.intimacy ?? [], occurrences: data.occurrences ?? [], reminders: data.reminders ?? [] }
}

export async function getLifeCalendarReminders(today: string, signal?: AbortSignal): Promise<CalendarReminder[]> {
  const params = new URLSearchParams({ today })
  const { data } = await request<Data<CalendarReminder[] | null>>(`/api/v1/life/calendar/reminders?${params.toString()}`, { signal })
  return data ?? []
}

export async function updateLifeCalendarSetting(input: {
  default_cycle_days: number
  default_duration_days: number
  remind_advance_days: number
  show_built_in_holidays: boolean
}): Promise<PeriodSetting> {
  return (await request<Data<PeriodSetting>>('/api/v1/life/calendar/settings', { method: 'PUT', body: JSON.stringify(input) })).data
}

export async function recordPeriodCycle(input: {
  action?: 'start' | 'end'
  start_date: string
  end_date?: string
  flow_level?: string
  pain_level?: string
  note?: string
}): Promise<PeriodCycle> {
  return (await request<Data<PeriodCycle>>('/api/v1/life/calendar/periods', { method: 'POST', body: JSON.stringify(input) })).data
}

export async function updatePeriodCycle(id: number, input: {
  start_date: string
  end_date?: string
  flow_level?: string
  pain_level?: string
  note?: string
}): Promise<PeriodCycle> {
  return (await request<Data<PeriodCycle>>(`/api/v1/life/calendar/periods/${id}`, { method: 'PUT', body: JSON.stringify(input) })).data
}

export async function deletePeriodCycle(id: number): Promise<void> {
  await request<Data<{ deleted: boolean }>>(`/api/v1/life/calendar/periods/${id}`, { method: 'DELETE' })
}

export async function recordIntimacyLog(input: {
  date: string
  delta?: number
  count?: number
  protection?: string
  note?: string
}): Promise<IntimacyLog | null> {
  return (await request<Data<IntimacyLog | null>>('/api/v1/life/calendar/intimacy', { method: 'POST', body: JSON.stringify(input) })).data
}

export async function createSpecialDate(input: {
  title: string
  kind: 'birthday' | 'anniversary' | 'holiday'
  calendar_type: 'solar' | 'lunar'
  month: number
  day: number
  start_year: number
  remind_advance_days: number
  note: string
}): Promise<SpecialDate> {
  return (await request<Data<SpecialDate>>('/api/v1/life/calendar/dates', { method: 'POST', body: JSON.stringify(input) })).data
}

export async function updateSpecialDate(id: number, input: {
  title: string
  kind: 'birthday' | 'anniversary' | 'holiday'
  calendar_type: 'solar' | 'lunar'
  month: number
  day: number
  start_year: number
  remind_advance_days: number
  note: string
}): Promise<SpecialDate> {
  return (await request<Data<SpecialDate>>(`/api/v1/life/calendar/dates/${id}`, { method: 'PUT', body: JSON.stringify(input) })).data
}

export async function deleteSpecialDate(id: number): Promise<void> {
  await request<Data<{ deleted: boolean }>>(`/api/v1/life/calendar/dates/${id}`, { method: 'DELETE' })
}
