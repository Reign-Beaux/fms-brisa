import { describe, expect, it } from 'vitest'
import { formatMoney } from './money'
describe('formatMoney', () => {
  it.each([['0', '$0.00'], ['-0.00', '$0.00'], ['+15', '$15.00'], ['1234567890123.456', '$1,234,567,890,123.46'], ['2300.005', '$2,300.01'], ['-2300', '$-2,300.00']])('formatea %s', (value, result) => expect(formatMoney(value)).toBe(result))
  it.each(['', 'abc', '1,000', null])('rechaza %s', value => expect(() => formatMoney(value as string)).toThrow(String(value)))
})
