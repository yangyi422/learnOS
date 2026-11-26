// Display-only purchase bands, in the API's integer minor units.
export function valueGrade(purchasePriceMinor: string) {
  const price = BigInt(purchasePriceMinor)
  if (price < 100000n) return '普通'
  if (price < 300000n) return '值得记录'
  if (price < 500000n) return '高价值'
  return '重大消费'
}
