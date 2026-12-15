import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { expenseService } from '@/services/expenseService'
import type { ExpensePayload } from '@/types/expense'

export function useExpenses(params: {
  page: Ref<number>
  perPage: Ref<number>
  petId?: Ref<string>
  category?: Ref<string>
  from?: Ref<string>
  to?: Ref<string>
}) {
  return useQuery({
    queryKey: computed(() => [
      'expenses',
      'list',
      {
        page: params.page.value,
        perPage: params.perPage.value,
        petId: params.petId?.value ?? '',
        category: params.category?.value ?? '',
        from: params.from?.value ?? '',
        to: params.to?.value ?? '',
      },
    ]),
    queryFn: () =>
      expenseService.list({
        page: params.page.value,
        perPage: params.perPage.value,
        petId: params.petId?.value || undefined,
        category: params.category?.value || undefined,
        from: params.from?.value || undefined,
        to: params.to?.value || undefined,
      }),
    staleTime: 0,
  })
}

export function useExpenseSummary(params: {
  petId?: Ref<string>
  from?: Ref<string>
  to?: Ref<string>
}) {
  return useQuery({
    queryKey: computed(() => [
      'expenses',
      'summary',
      {
        petId: params.petId?.value ?? '',
        from: params.from?.value ?? '',
        to: params.to?.value ?? '',
      },
    ]),
    queryFn: () =>
      expenseService
        .summary({
          petId: params.petId?.value || undefined,
          from: params.from?.value || undefined,
          to: params.to?.value || undefined,
        })
        .then((r) => r.data),
    staleTime: 0,
  })
}

function invalidateExpenses(queryClient: ReturnType<typeof useQueryClient>) {
  queryClient.invalidateQueries({ queryKey: ['expenses'] })
  queryClient.invalidateQueries({ queryKey: ['activity'] })
}

export function useCreateExpense() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: ExpensePayload) => expenseService.create(payload).then((r) => r.data),
    onSuccess: () => invalidateExpenses(queryClient),
  })
}

export function useUpdateExpense() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: ExpensePayload }) =>
      expenseService.update(id, payload).then((r) => r.data),
    onSuccess: () => invalidateExpenses(queryClient),
  })
}

export function useDeleteExpense() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => expenseService.remove(id),
    onSuccess: () => invalidateExpenses(queryClient),
  })
}
