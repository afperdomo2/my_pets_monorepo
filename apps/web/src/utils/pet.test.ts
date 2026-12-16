import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  calcAge,
  estimatedBirthDate,
  formatAge,
  formatBirthDate,
  formatWeightLegacy,
  isBirthdayToday,
  lifeStageLabel,
  toGramsLegacy,
} from '@/utils/pet'

describe('pet utils', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-03-14T12:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('calcAge devuelve años y meses', () => {
    expect(calcAge('2023-05-14')).toEqual({ years: 2, months: 10 })
  })

  it('formatAge formatea la edad', () => {
    expect(formatAge({ years: 1, months: 2 })).toBe('1 año, 2 meses')
    expect(formatAge({ years: 0, months: 0 })).toBe('Recién nacido')
  })

  it('isBirthdayToday detecta el cumpleaños', () => {
    expect(isBirthdayToday('2020-03-14')).toBe(true)
    expect(isBirthdayToday('2020-03-15')).toBe(false)
  })

  it('formatWeightLegacy y toGramsLegacy delegan en formatters', () => {
    expect(formatWeightLegacy(1500)).toBe('1.5 kg')
    expect(toGramsLegacy(2, 'kg')).toBe(2000)
  })

  it('estimatedBirthDate calcula la fecha estimada', () => {
    expect(estimatedBirthDate(2, 1)).toBe('2024-02-14')
  })

  it('formatBirthDate formatea la fecha en español sin desfase UTC', () => {
    expect(formatBirthDate('2022-01-12T00:00:00Z')).toBe('12 de enero de 2022')
  })

  it('lifeStageLabel traduce etapas conocidas y conserva desconocidas', () => {
    expect(lifeStageLabel('puppy')).toBe('Cachorro')
    expect(lifeStageLabel('kitten')).toBe('Gatito')
    expect(lifeStageLabel('etapa-desconocida')).toBe('etapa-desconocida')
  })
})
