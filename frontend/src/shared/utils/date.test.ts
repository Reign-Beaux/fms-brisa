import { describe, expect, it } from 'vitest'
import { currentMonth, formatDate, formatDateTime, today } from './date'
describe('fechas', () => {
  it('formatea sin cambiar de día', () => expect(formatDate('2026-01-01')).toMatch(/01.*ene.*2026/))
  it.each(['2026-13-01', '2026-02-30', ''])('rechaza %s', value => expect(() => formatDate(value)).toThrow())
  it('usa la zona de Ciudad de México', () => { const now = new Date('2026-12-01T05:00:00Z'); expect(today(now)).toBe('2026-11-30'); expect(currentMonth(now)).toBe('2026-11') })
})

it('formatea fecha y hora en Ciudad de México y rechaza fechas inválidas', () => { expect(formatDateTime('2026-12-01T05:00:00Z')).toMatch(/30\/11\/26.*11:00/); expect(() => formatDateTime('mal')).toThrow() })
