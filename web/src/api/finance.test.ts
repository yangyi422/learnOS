import { describe, expect, it } from 'vitest'
import {
  financeMoney,
  financeShare,
  groupTransactionsByDay,
  minorToDecimalInput,
  monthIncomplete,
  parseFinanceSyncDraft,
  shiftYearMonth,
  syncStatusLabel,
  type Transaction,
} from './finance'
describe('financial exact values and local calendar', () => {
  it('formats minor units without floating point loss', () => {
    expect(financeMoney('10')).toBe('0.10')
    expect(financeMoney('-1')).toBe('-0.01')
    expect(financeMoney('9999999999999999')).toBe('99,999,999,999,999.99')
    expect(financeShare('1', '3')).toBe('33.3%')
    expect(financeShare('1', '0')).toBe('—')
    expect(minorToDecimalInput('990')).toBe('9.90')
    expect(minorToDecimalInput('-2850')).toBe('-28.50')
  })
  it('marks incomplete months using local date fields', () => {
    const now = new Date(2026, 9, 1, 0, 1)
    expect(monthIncomplete('2026-10', now)).toBe(true)
    expect(monthIncomplete('2026-09', now)).toBe(false)
    expect(monthIncomplete('2026-11', now)).toBe(true)
    expect(shiftYearMonth('2026', '01', -1)).toEqual({ year: '2025', month: '12' })
    expect(shiftYearMonth('2026', '12', 1)).toEqual({ year: '2027', month: '01' })
  })
  it('groups transactions by day with exact minor unit totals', () => {
    const mk = (id: number, occurred_at: string, kind: string, amount_minor: string): Transaction => ({
      id, external_id: `sync_${id}`, occurred_at, kind, amount_minor, currency: 'CNY',
      category: '餐饮', subcategory: '', note: '', tags: [], source: 'iOS快捷指令',
      batch_id: 0, created_at: '', updated_at: '',
    })
    const groups = groupTransactionsByDay([
      mk(1, '2026-12-14 09:37:00', 'expense', '990'),
      mk(2, '2026-12-14 12:10:00', 'expense', '2500'),
      mk(3, '2026-12-14 18:00:00', 'income', '10000'),
      mk(4, '2026-12-13 20:00:00', 'expense', '1500'),
    ])
    expect(groups).toHaveLength(2)
    expect(groups[0]?.date).toBe('2026-12-14')
    expect(groups[0]?.label).toBe('12月14日')
    expect(groups[0]?.weekday).toBe('周一')
    expect(groups[0]?.expense_minor).toBe('3490')
    expect(groups[0]?.income_minor).toBe('10000')
    expect(groups[1]?.expense_minor).toBe('1500')
  })
  it('parses finance sync drafts safely and maps status labels', () => {
    expect(parseFinanceSyncDraft('')).toEqual({})
    expect(parseFinanceSyncDraft('not-json')).toEqual({})
    expect(parseFinanceSyncDraft('{"kind":"支出","amount":"28.50","category":"餐饮"}')).toEqual({
      kind: '支出',
      amount: '28.50',
      category: '餐饮',
    })
    expect(syncStatusLabel('auto_recorded')).toBe('已自动入账')
    expect(syncStatusLabel('needs_review')).toBe('待核对')
    expect(syncStatusLabel('confirmed')).toBe('已确认入账')
    expect(syncStatusLabel('ignored')).toBe('已忽略')
  })
})
