import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { careService } from '@/services/careService'
import type { CareLogPayload, CareTaskPayload } from '@/types/care'

export function useCareTasks(petId?: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['care-tasks', petId?.value ?? 'all']),
    queryFn: () => careService.listTasks({ petId: petId?.value }).then((r) => r.data),
    enabled: computed(() => !petId || petId.value.length > 0),
    staleTime: 0,
  })
}

export function useCareLogs(petId?: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['care-logs', petId?.value ?? 'all']),
    queryFn: () => careService.listLogs({ petId: petId?.value }).then((r) => r.data),
    enabled: computed(() => !petId || petId.value.length > 0),
    staleTime: 0,
  })
}

export function useTodayCare(date?: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['care-tasks', 'today', date?.value ?? '']),
    queryFn: () => careService.today(date?.value).then((r) => r.data),
    staleTime: 0,
  })
}

function invalidateCareQueries(queryClient: ReturnType<typeof useQueryClient>) {
  queryClient.invalidateQueries({ queryKey: ['care-tasks'] })
  queryClient.invalidateQueries({ queryKey: ['care-logs'] })
  queryClient.invalidateQueries({ queryKey: ['activity'] })
}

export function useCreateCareTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CareTaskPayload) => careService.createTask(payload).then((r) => r.data),
    onSuccess: () => invalidateCareQueries(queryClient),
  })
}

export function useUpdateCareTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: CareTaskPayload }) =>
      careService.updateTask(id, payload).then((r) => r.data),
    onSuccess: () => invalidateCareQueries(queryClient),
  })
}

export function useDeleteCareTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => careService.removeTask(id),
    onSuccess: () => invalidateCareQueries(queryClient),
  })
}

export function useCreateCareLog() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CareLogPayload) => careService.createLog(payload).then((r) => r.data),
    onSuccess: () => invalidateCareQueries(queryClient),
  })
}

export function useDeleteCareLog() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => careService.deleteLog(id),
    onSuccess: () => invalidateCareQueries(queryClient),
  })
}
