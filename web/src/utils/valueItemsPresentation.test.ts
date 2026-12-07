import { expect, it } from 'vitest'
import { valueGrade, valueStatusLabel } from './valueItemsPresentation'

it.each([
  ['0', '普通'], ['99999', '普通'], ['100000', '值得记录'], ['299999', '值得记录'],
  ['300000', '高价值'], ['499999', '高价值'], ['500000', '重大消费'], ['999999999999', '重大消费'],
])('purchase band at %s minor units is %s', (amount, grade) => {
  expect(valueGrade(amount)).toBe(grade)
})

it('shares one status wording between the item list and the item detail', () => {
  expect(valueStatusLabel('active')).toBe('在用')
  expect(valueStatusLabel('paused')).toBe('暂停')
  expect(valueStatusLabel('sold')).toBe('已售出')
  expect(valueStatusLabel('retired')).toBe('已报废')
  expect(valueStatusLabel('unknown')).toBe('unknown')
})
