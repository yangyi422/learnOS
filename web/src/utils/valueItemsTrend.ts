// This is a formula projection, not a reconstruction of observed history.
// All money math stays in integer minor units; Number is used only for SVG geometry.
export function valueCostAtDay(price: string, days: number): string {
  const d = BigInt(Math.max(1, Math.trunc(days)))
  return ((BigInt(price) * 2n + d) / (d * 2n)).toString()
}
export function valueTrend(price: string, currentDays: number, horizonDays: number) {
  const start = Math.max(1, currentDays), end = Math.max(start + 1, horizonDays)
  return Array.from({ length: 25 }, (_, i) => {
    const days = Math.round(start + (end - start) * i / 24)
    return { days, daily_cost_minor: valueCostAtDay(price, days) }
  })
}
