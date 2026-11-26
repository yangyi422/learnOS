import { describe, expect, it } from 'vitest'
import { valueCostAtDay, valueTrend } from './valueItemsTrend'
describe('物品日均成本公式曲线', () => {
  it('用整数计算并四舍五入，保留零金额与最大金额精度', () => {
    expect(valueCostAtDay('1', 2)).toBe('1')
    expect(valueCostAtDay('1', 3)).toBe('0')
    expect(valueCostAtDay('0', 100)).toBe('0')
    expect(valueCostAtDay('999999999999', 3)).toBe('333333333333')
  })
  it('从当前有效天数向未来推算，每个点均符合购买价除以天数', () => {
    const series = valueTrend('799900', 521, 1616)
    expect(series[0]).toEqual({ days: 521, daily_cost_minor: '1535' })
    expect(series.at(-1)?.days).toBe(1616)
    for (const p of series) expect(p.daily_cost_minor).toBe(valueCostAtDay('799900', p.days))
    expect(series.every((p, i) => i === 0 || BigInt(p.daily_cost_minor) <= BigInt(series[i-1]!.daily_cost_minor))).toBe(true)
  })
})
