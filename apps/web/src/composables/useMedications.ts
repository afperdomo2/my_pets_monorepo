import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { medicationService } from '@/services/medicationService'
import type { MedicationLogPayload, MedicationPayload } from '@/types/medication'

export function todayLocalDate(): string {
  const now = new Date()
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function useMedications(petId: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['medications', 'pet', petId.value]),
    queryFn: () => medicationService.list({ petId: petId.value }).then((r) => r.data),
    enabled: computed(() => petId.value.length > 0),
    staleTime: 0,
  })
}

export function useTodayMedications(date?: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['medications', 'today', date?.value ?? '']),
    queryFn: () => medicationService.today(date?.value).then((r) => r.data),
    staleTime: 0,
  })
}

export function useMedicationLogs(medicationId: Ref<string>, enabled?: Ref<boolean>) {
  return useQuery({
    queryKey: computed(() => ['medications', medicationId.value, 'logs']),
    queryFn: () => medicationService.listLogs(medicationId.value).then((r) => r.data),
    enabled: computed(() => medicationId.value.length > 0 && (enabled?.value ?? true)),
    staleTime: 0,
  })
}

function invalidateMedicationQueries(queryClient: ReturnType<typeof useQueryClient>) {
  queryClient.invalidateQueries({ queryKey: ['medications'] })
  queryClient.invalidateQueries({ queryKey: ['reports'] })
}

export function useCreateMedication() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: MedicationPayload) =>
      medicationService.create(payload).then((r) => r.data),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}

export function useUpdateMedication() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: MedicationPayload }) =>
      medicationService.update(id, payload).then((r) => r.data),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}

export function useUpdateMedicationStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      medicationService.updateStatus(id, status).then((r) => r.data),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}

export function useDeleteMedication() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => medicationService.remove(id),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}

export function useCreateMedicationLog() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ medicationId, payload }: { medicationId: string; payload: MedicationLogPayload }) =>
      medicationService.createLog(medicationId, payload).then((r) => r.data),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}

export function useDeleteMedicationLog() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (logId: string) => medicationService.deleteLog(logId),
    onSuccess: () => invalidateMedicationQueries(queryClient),
  })
}
