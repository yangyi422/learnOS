// Display-only purchase bands, in the API's integer minor units.
// 物品状态文案只有一份来源：物品列表与物品详情共用。
const valueStatusLabels: Record<string, string> = { active: '在用', paused: '暂停', sold: '已售出', retired: '已报废' }
export function valueStatusLabel(status: string): string { return valueStatusLabels[status] ?? status }

export function valueGrade(purchasePriceMinor: string) {
  const price = BigInt(purchasePriceMinor)
  if (price < 100000n) return '普通'
  if (price < 300000n) return '值得记录'
  if (price < 500000n) return '高价值'
  return '重大消费'
}
