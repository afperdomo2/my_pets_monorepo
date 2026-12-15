import type { ExpenseCategory } from '@/types/expense'

export const EXPENSE_CATEGORIES = [
  'vet', 'food', 'medicine', 'grooming', 'insurance', 'accessories', 'other',
] as const

export const EXPENSE_CATEGORY_LABELS: Record<ExpenseCategory, string> = {
  vet: 'Veterinario',
  food: 'Alimentación',
  medicine: 'Medicamentos',
  grooming: 'Peluquería',
  insurance: 'Seguro',
  accessories: 'Accesorios',
  other: 'Otros',
}

export const CURRENCIES = ['COP', 'USD', 'EUR', 'MXN', 'ARS', 'CLP', 'PEN'] as const

export function getExpenseCategoryLabel(category: string): string {
  return EXPENSE_CATEGORY_LABELS[category as ExpenseCategory] ?? category
}

export function formatMoney(cents: number, currency: string): string {
  try {
    return new Intl.NumberFormat('es-ES', {
      style: 'currency',
      currency,
      maximumFractionDigits: 2,
    }).format(cents / 100)
  } catch {
    return `${(cents / 100).toFixed(2)} ${currency}`
  }
}
