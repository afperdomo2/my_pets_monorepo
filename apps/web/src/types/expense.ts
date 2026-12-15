import type { ApiResponse } from '@/types/shared'

export type ExpenseCategory =
  | 'vet'
  | 'food'
  | 'medicine'
  | 'grooming'
  | 'insurance'
  | 'accessories'
  | 'other'

export interface Expense {
  id: string
  user_id: string
  pet_id: string | null
  category: ExpenseCategory
  amount_cents: number
  currency: string
  date: string
  description: string
  created_at: string
  updated_at: string
}

export interface ExpensePayload {
  pet_id?: string | null
  category: ExpenseCategory
  amount_cents: number
  currency: string
  date: string
  description: string
}

export interface ExpenseCategoryTotal {
  category: string
  total_cents: number
}

export interface ExpenseCurrencySummary {
  currency: string
  total_cents: number
  by_category: ExpenseCategoryTotal[]
}

export interface ExpenseSummary {
  from: string
  to: string
  currencies: ExpenseCurrencySummary[]
}

export type ExpenseResponse = ApiResponse<Expense>
export type ExpenseSummaryResponse = ApiResponse<ExpenseSummary>
