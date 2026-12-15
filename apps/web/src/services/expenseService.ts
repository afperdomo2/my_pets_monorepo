import type {
  ExpensePayload,
  ExpenseResponse,
  ExpenseSummaryResponse,
} from '@/types/expense'
import type { PaginatedResponse } from '@/types/shared'
import type { Expense } from '@/types/expense'
import { get, post, put, del } from '@/services/http'

export const expenseService = {
  list(params?: {
    page?: number
    perPage?: number
    petId?: string
    category?: string
    from?: string
    to?: string
  }): Promise<PaginatedResponse<Expense>> {
    const query = new URLSearchParams()
    if (params?.page) query.set('page', String(params.page))
    if (params?.perPage) query.set('per_page', String(params.perPage))
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.category) query.set('category', params.category)
    if (params?.from) query.set('from', params.from)
    if (params?.to) query.set('to', params.to)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/expenses${suffix}`)
  },

  create(payload: ExpensePayload): Promise<ExpenseResponse> {
    return post('/expenses', payload)
  },

  update(id: string, payload: ExpensePayload): Promise<ExpenseResponse> {
    return put(`/expenses/${id}`, payload)
  },

  remove(id: string): Promise<{ message: string }> {
    return del(`/expenses/${id}`)
  },

  summary(params?: { petId?: string; from?: string; to?: string }): Promise<ExpenseSummaryResponse> {
    const query = new URLSearchParams()
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.from) query.set('from', params.from)
    if (params?.to) query.set('to', params.to)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/expenses/summary${suffix}`)
  },
}
