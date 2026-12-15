import { request } from './http'
export interface Ledger { id: number; name: string; revision: number }
export interface Transaction { id: number; external_id: string; occurred_at: string; kind: string; amount_minor: string; currency: string; category: string; subcategory: string; note: string; tags: string[]; raw?: Record<string, string>; source: string; batch_id: number; created_at: string; updated_at: string }
export interface Batch { id: number; ledger_id: number; filename: string; status: string; added: number; updated: number; unchanged: number; missing: number; removed: number; row_count: number; complete_scope: boolean; scope_from: string; scope_to: string; created_at: string; imported_at: string | null; undone_at: string | null }
export interface Preview { batch: Batch | null; parse: { total: number; invalid: number; income: number; expense: number; transfer: number; from: string; to: string; errors: { line: number; message: string }[] }; sample: Transaction[]; warnings: string[] }
export interface Amount { name: string; amount_minor: string; count: number; children?: Amount[] }
export interface Summary { count: number; income_minor: string; expense_minor: string; difference_minor: string; currency: string; coverage_from: string; coverage_to: string; last_import: string | null; years: string[]; currencies: string[]; all_tags: string[]; all_categories: string[]; months: { month: string; income_minor: string; expense_minor: string; count: number }[]; categories: Amount[]; tags: Amount[] }
export interface TransactionPage { items: Transaction[]; total: number; page: number; page_size: number; expense_minor: string; income_minor: string; transfer_minor: string; difference_minor: string }
export interface TransactionInput {
  occurred_at: string
  kind: string
  amount: string
  currency: string
  category: string
  subcategory: string
  account: string
  note: string
  tags: string[]
}
export interface TransactionDayGroup {
  date: string
  label: string
  weekday: string
  expense_minor: string
  income_minor: string
  items: Transaction[]
}
export interface FinanceSyncCategoryOption { category: string; subcategory: string }
export interface FinanceSyncConfig { default_ledger_name: string; rules_text: string; updated_at: string; known_categories: FinanceSyncCategoryOption[] }
export interface FinanceSyncParsed { kind?: string; amount?: string; currency?: string; occurred_at?: string; category?: string; subcategory?: string; account?: string; note?: string; tags?: string[]; confidence?: string; unclear_reason?: string }
export type FinanceSyncStatus = 'auto_recorded' | 'needs_review' | 'confirmed' | 'ignored'
export interface FinanceSyncRecord {
  id: number
  ledger_id: number
  ledger_name: string
  transaction_id: number | null
  external_id: string
  idempotency_key: string
  source_text: string
  source_hash: string
  status: FinanceSyncStatus | string
  confidence: string
  unclear_reason: string
  parsed_json: string
  error_message: string
  captured_at: string
  created_at: string
  updated_at: string
}
export interface FinanceSyncPage { items: FinanceSyncRecord[]; total: number; needs_review_count: number; page: number; page_size: number }
export interface FinanceSyncCorrection {
  ledger_name: string
  kind: string
  amount: string
  currency: string
  occurred_at: string
  category: string
  subcategory: string
  account: string
  note: string
  tags: string[]
}
export type FinanceBudgetSource = 'month_override' | 'ledger_default' | 'none'
export type FinanceBudgetScope = 'ledger_default' | 'month_override'
export interface FinanceMonthlyBudget {
  ledger_id: number
  month: string
  currency: string
  effective_target_minor: string
  source: FinanceBudgetSource
  default_target_minor: string
  month_override_target_minor: string
}
export interface FinanceMonthlyBudgetInput {
  scope: FinanceBudgetScope
  month: string
  currency?: string
  target: string
}
export type FinanceMonthlyAdviceStatus = 'on_track' | 'caution' | 'over_budget'
export type FinanceMonthlyAdviceItemKind = 'pace' | 'category' | 'upcoming'
export interface FinanceMonthlyAdviceItem {
  kind: FinanceMonthlyAdviceItemKind
  title: string
  detail: string
}
export interface FinanceMonthlyAdviceDetail {
  status: FinanceMonthlyAdviceStatus
  headline: string
  suggested_daily_minor: string
  items: FinanceMonthlyAdviceItem[]
  generated_date: string
  generated_at: string
  snapshot_expense_minor: string
  snapshot_tx_count: number
  snapshot_target_minor: string
  provider: string
  model: string
}
export interface FinanceMonthlyAdvice {
  ledger_id: number
  month: string
  currency: string
  is_current_month: boolean
  elapsed_days: number
  remaining_days: number
  current_expense_minor: string
  current_tx_count: number
  budget: FinanceMonthlyBudget
  advice: FinanceMonthlyAdviceDetail | null
  stale: boolean
  delta_expense_minor: string
  delta_tx_count: number
  budget_changed: boolean
  should_auto_refresh: boolean
}
export const financeHeaders = ['ID', '时间', '分类', '二级分类', '类型', '金额', '币种', '账户1', '账户2', '备注', '已报销', '手续费', '优惠券', '记账者', '账单标记', '标签', '账单图片', '关联账单']
async function data<T>(path: string, init?: RequestInit) { return (await request<{ data: T }>(`/api/v1/finance${path}`, init)).data }
export const listLedgers = () => data<Ledger[]>('/ledgers')
export const previewFinance = (body: FormData) => data<Preview>('/preview', { method: 'POST', body })
export const importFinance = (id: number, remove: boolean) => data<Batch>(`/batches/${id}/import`, { method: 'POST', body: JSON.stringify({ remove_missing: remove, confirm_missing: remove, confirm_stable_ids: remove }) })
export const undoFinance = (id: number) => data<Batch>(`/batches/${id}/undo`, { method: 'POST', body: '{}' })
export const listBatches = (ledger: number) => data<Batch[]>(`/ledgers/${ledger}/batches`)
export const getSummary = (ledger: number, params: URLSearchParams) => data<Summary>(`/ledgers/${ledger}/summary?${params}`)
export const listTransactions = (ledger: number, params: URLSearchParams) => data<TransactionPage>(`/ledgers/${ledger}/transactions?${params}`)
export const getTransaction = (ledger: number, id: number) => data<Transaction>(`/ledgers/${ledger}/transactions/${id}`)
export const createTransaction = (ledger: number, input: TransactionInput) => data<Transaction>(`/ledgers/${ledger}/transactions`, { method: 'POST', body: JSON.stringify(input) })
export const updateTransaction = (ledger: number, id: number, input: TransactionInput) => data<Transaction>(`/ledgers/${ledger}/transactions/${id}`, { method: 'PUT', body: JSON.stringify(input) })
export const deleteTransaction = (ledger: number, id: number) => data<{ deleted: boolean }>(`/ledgers/${ledger}/transactions/${id}`, { method: 'DELETE' })
export const getFinanceSyncConfig = () => data<FinanceSyncConfig>('/sync/config')
export const updateFinanceSyncConfig = (input: { default_ledger_name: string; rules_text: string }) => data<FinanceSyncConfig>('/sync/config', { method: 'PUT', body: JSON.stringify(input) })
export const listFinanceSyncRecords = (params: { status?: string; page?: number; page_size?: number } = {}) => {
  const query = new URLSearchParams()
  if (params.status) query.set('status', params.status)
  if (params.page) query.set('page', String(params.page))
  if (params.page_size) query.set('page_size', String(params.page_size))
  const qs = query.toString()
  return data<FinanceSyncPage>(`/sync/records${qs ? `?${qs}` : ''}`)
}
export const confirmFinanceSyncRecord = (id: number, input: FinanceSyncCorrection) => data<FinanceSyncRecord>(`/sync/records/${id}/confirm`, { method: 'POST', body: JSON.stringify(input) })
export const ignoreFinanceSyncRecord = (id: number) => data<FinanceSyncRecord>(`/sync/records/${id}/ignore`, { method: 'POST', body: '{}' })
export const getFinanceMonthlyBudget = (ledger: number, month: string, currency = '') => {
  const query = new URLSearchParams({ month })
  if (currency) query.set('currency', currency)
  return data<FinanceMonthlyBudget>(`/ledgers/${ledger}/monthly-budget?${query}`)
}
export const saveFinanceMonthlyBudget = (ledger: number, input: FinanceMonthlyBudgetInput) =>
  data<FinanceMonthlyBudget>(`/ledgers/${ledger}/monthly-budget`, { method: 'PUT', body: JSON.stringify(input) })
export const getFinanceMonthlyAdvice = (ledger: number, month: string, currency = '') => {
  const query = new URLSearchParams({ month })
  if (currency) query.set('currency', currency)
  return data<FinanceMonthlyAdvice>(`/ledgers/${ledger}/monthly-advice?${query}`)
}
export const refreshFinanceMonthlyAdvice = (ledger: number, month: string, currency = '') =>
  data<FinanceMonthlyAdvice>(`/ledgers/${ledger}/monthly-advice/refresh`, {
    method: 'POST',
    body: JSON.stringify({ month, currency }),
  })
export function parseFinanceSyncDraft(raw: string): FinanceSyncParsed {
  if (!raw?.trim()) return {}
  try {
    const parsed = JSON.parse(raw)
    return parsed && typeof parsed === 'object' ? parsed as FinanceSyncParsed : {}
  } catch {
    return {}
  }
}
export const syncStatusLabel = (status: string) => ({ auto_recorded: '已自动入账', needs_review: '待核对', confirmed: '已确认入账', ignored: '已忽略' })[status as FinanceSyncStatus] ?? status
export function financeMoney(value: string) { const n = BigInt(value); const a = n < 0n ? -n : n; return `${n < 0n ? '-' : ''}${(a / 100n).toLocaleString('zh-CN')}.${String(a % 100n).padStart(2, '0')}` }
export function financeShare(value: string, total: string) { const v = BigInt(value), t = BigInt(total); return t > 0n ? `${Number(v * 1000n / t) / 10}%` : '—' }
export const kindLabel = (kind: string) => ({ income: '收入', expense: '支出', transfer: '转账' })[kind as 'income'] ?? kind
export function monthIncomplete(month: string, now = new Date()) { return month >= `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}` }
export function minorToDecimalInput(value: string): string {
  const n = BigInt(value || '0')
  const neg = n < 0n
  const a = neg ? -n : n
  return `${neg ? '-' : ''}${a / 100n}.${String(a % 100n).padStart(2, '0')}`
}
export function currentYearMonth(now = new Date()): { year: string; month: string } {
  return { year: String(now.getFullYear()), month: String(now.getMonth() + 1).padStart(2, '0') }
}
export function shiftYearMonth(year: string, month: string, delta: number): { year: string; month: string } {
  const y = Number(year), m = Number(month) - 1
  const d = new Date(y, m + delta, 1)
  return { year: String(d.getFullYear()), month: String(d.getMonth() + 1).padStart(2, '0') }
}
const zhWeekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
export function groupTransactionsByDay(items: Transaction[]): TransactionDayGroup[] {
  const map = new Map<string, { date: string; expense: bigint; income: bigint; items: Transaction[] }>()
  for (const item of items) {
    const date = (item.occurred_at || '').slice(0, 10) || '未知日期'
    let entry = map.get(date)
    if (!entry) {
      entry = { date, expense: 0n, income: 0n, items: [] }
      map.set(date, entry)
    }
    entry.items.push(item)
    const amt = BigInt(item.amount_minor || '0')
    if (item.kind === 'expense') entry.expense += amt
    else if (item.kind === 'income') entry.income += amt
  }
  return Array.from(map.values()).map(g => {
    let label = g.date
    let weekday = ''
    if (/^\d{4}-\d{2}-\d{2}$/.test(g.date)) {
      const [y, m, d] = g.date.split('-').map(Number)
      const dt = new Date(y!, m! - 1, d!)
      label = `${m}月${d}日`
      weekday = zhWeekdays[dt.getDay()] ?? ''
    }
    return {
      date: g.date,
      label,
      weekday,
      expense_minor: g.expense.toString(),
      income_minor: g.income.toString(),
      items: g.items,
    }
  })
}
