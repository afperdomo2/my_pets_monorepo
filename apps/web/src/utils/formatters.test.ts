import { describe, expect, it } from 'vitest'
import {
  capitalize,
  capitalizeWords,
  escapeHtml,
  formatAge,
  formatNumber,
  formatWeight,
  generateId,
  getInitials,
  isValidEmail,
  toGrams,
  truncate,
} from '@/utils/formatters'

describe('formatters', () => {
  it('capitalize y capitalizeWords', () => {
    expect(capitalize('hola')).toBe('Hola')
    expect(capitalize('')).toBe('')
    expect(capitalizeWords('hola mundo feliz')).toBe('Hola Mundo Feliz')
    expect(capitalizeWords('')).toBe('')
  })

  it('truncate corta y agrega ellipsis solo si hace falta', () => {
    expect(truncate('abcdefghij', 5)).toBe('abcde...')
    expect(truncate('abc', 5)).toBe('abc')
    expect(truncate('', 5)).toBe('')
  })

  it('formatNumber formatea según locale', () => {
    expect(formatNumber(1234567, 'en-US')).toBe('1,234,567')
    expect(formatNumber(1234.5, 'en-US')).toBe('1,234.5')
  })

  it('formatWeight convierte gramos a texto legible', () => {
    expect(formatWeight(0)).toBe('0 g')
    expect(formatWeight(850)).toBe('850 g')
    expect(formatWeight(1500)).toBe('1.5 kg')
    expect(formatWeight(2000)).toBe('2 kg')
    expect(formatWeight(1234)).toBe('1.23 kg')
  })

  it('toGrams convierte kg y g a gramos redondeados', () => {
    expect(toGrams(1.5, 'kg')).toBe(1500)
    expect(toGrams(2.345, 'kg')).toBe(2345)
    expect(toGrams(850.4, 'g')).toBe(850)
  })

  it('formatAge pluraliza y formatea años y meses', () => {
    expect(formatAge(0, 0)).toBe('Recién nacido')
    expect(formatAge(0, 1)).toBe('1 mes')
    expect(formatAge(0, 5)).toBe('5 meses')
    expect(formatAge(1, 0)).toBe('1 año')
    expect(formatAge(3, 0)).toBe('3 años')
    expect(formatAge(3, 2)).toBe('3 años, 2 meses')
  })

  it('getInitials obtiene hasta dos iniciales', () => {
    expect(getInitials('Juan Pérez')).toBe('JP')
    expect(getInitials('Ana María López')).toBe('AM')
    expect(getInitials('')).toBe('')
  })

  it('isValidEmail valida emails básicos', () => {
    expect(isValidEmail('demo@mypets.local')).toBe(true)
    expect(isValidEmail('sin-arroba.com')).toBe(false)
    expect(isValidEmail('a@b')).toBe(false)
  })

  it('generateId genera un id con timestamp y sufijo', () => {
    expect(generateId()).toMatch(/^\d+-[a-z0-9]+$/)
  })

  it('escapeHtml escapa caracteres peligrosos', () => {
    expect(escapeHtml(`<a href="x">Tom & Jerry's</a>`)).toBe(
      '&lt;a href=&quot;x&quot;&gt;Tom &amp; Jerry&#39;s&lt;/a&gt;',
    )
  })
})
