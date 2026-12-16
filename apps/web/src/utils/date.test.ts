import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  calculateAge,
  estimateBirthDate,
  formatDate,
  formatDateOnly,
  formatRelativeDate,
  getMonthName,
  isBirthday,
  isToday,
  isValidDate,
  parseISO,
  toISODate,
} from '@/utils/date'

describe('date utils', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-03-14T12:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('parseISO convierte un string ISO a Date', () => {
    const parsed = parseISO('2026-03-14T10:30:00Z')
    expect(parsed).toBeInstanceOf(Date)
    expect(parsed.toISOString()).toBe('2026-03-14T10:30:00.000Z')
  })

  it('formatDate formatea con locale y opciones', () => {
    const formatted = formatDate('2026-03-14T12:00:00Z', 'es-ES', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
      timeZone: 'UTC',
    })
    expect(formatted).toBe('14 de marzo de 2026')
  })

  it('formatDateOnly formatea fechas YYYY-MM-DD sin desfase de timezone', () => {
    expect(formatDateOnly('2026-03-14T23:30:00Z')).toBe('14 mar 2026')
    expect(formatDateOnly('2026-03-14')).toBe('14 mar 2026')
    expect(formatDateOnly(null)).toBe('—')
    expect(formatDateOnly(undefined, 'N/A')).toBe('N/A')
    expect(formatDateOnly('fecha-invalida')).toBe('—')
  })

  it('formatRelativeDate devuelve hoy, ayer y días', () => {
    expect(formatRelativeDate('2026-03-14T12:00:00Z')).toBe('hoy')
    expect(formatRelativeDate('2026-03-13T12:00:00Z')).toBe('ayer')
    expect(formatRelativeDate('2026-03-11T12:00:00Z')).toContain('3')
  })

  it('isToday compara el día UTC actual', () => {
    expect(isToday('2026-03-14')).toBe(true)
    expect(isToday('2026-03-13')).toBe(false)
  })

  it('isBirthday compara día y mes ignorando el año', () => {
    expect(isBirthday('2020-03-14')).toBe(true)
    expect(isBirthday('2020-03-15')).toBe(false)
  })

  it('toISODate devuelve YYYY-MM-DD en UTC', () => {
    expect(toISODate(new Date('2026-03-14T23:30:00Z'))).toBe('2026-03-14')
    expect(toISODate(new Date('2026-01-05T00:00:00Z'))).toBe('2026-01-05')
  })

  it('calculateAge calcula años y meses', () => {
    expect(calculateAge('2023-05-14')).toEqual({ years: 2, months: 10 })
    expect(calculateAge('2024-03-15')).toEqual({ years: 1, months: 11 })
  })

  it('estimateBirthDate calcula la fecha estimada y ajusta fin de mes', () => {
    expect(estimateBirthDate(2, 1)).toBe('2024-02-14')

    vi.setSystemTime(new Date('2026-03-31T12:00:00Z'))
    expect(estimateBirthDate(0, 1)).toBe('2026-02-28')
  })

  it('isValidDate detecta fechas válidas e inválidas', () => {
    expect(isValidDate('2026-03-14')).toBe(true)
    expect(isValidDate(new Date('2026-03-14T12:00:00Z'))).toBe(true)
    expect(isValidDate('no-es-una-fecha')).toBe(false)
  })

  it('getMonthName devuelve el nombre del mes', () => {
    expect(getMonthName(2)).toBe('marzo')
    expect(getMonthName(0)).toBe('enero')
  })
})
