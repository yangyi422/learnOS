import { expect, it } from 'vitest'
import { valueGrade } from './valueItemsPresentation'

it.each([
  ['0', '普通'], ['99999', '普通'], ['100000', '值得记录'], ['299999', '值得记录'],
  ['300000', '高价值'], ['499999', '高价值'], ['500000', '重大消费'], ['999999999999', '重大消费'],
])('purchase band at %s minor units is %s', (amount, grade) => {
  expect(valueGrade(amount)).toBe(grade)
})
