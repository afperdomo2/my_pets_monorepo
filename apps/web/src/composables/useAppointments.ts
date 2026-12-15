import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { appointmentService } from '@/services/appointmentService'
import type { AppointmentPayload } from '@/types/appointment'

export function useAppointments(params: {
  scope: Ref<string>
  page: Ref<number>
  perPage: Ref<number>
  petId?: Ref<string>
}) {
  return useQuery({
    queryKey: computed(() => [
      'appointments',
      'list',
      {
        scope: params.scope.value,
        page: params.page.value,
        perPage: params.perPage.value,
        petId: params.petId?.value ?? '',
      },
    ]),
    queryFn: () =>
      appointmentService.list({
        scope: params.scope.value || undefined,
        page: params.page.value,
        perPage: params.perPage.value,
        petId: params.petId?.value || undefined,
      }),
    staleTime: 0,
  })
}

export function useUpcomingAppointments(limit = 5) {
  return useQuery({
    queryKey: ['appointments', 'upcoming', limit],
    queryFn: () => appointmentService.upcoming(limit).then((r) => r.data),
    staleTime: 0,
  })
}

function invalidateAppointments(queryClient: ReturnType<typeof useQueryClient>) {
  queryClient.invalidateQueries({ queryKey: ['appointments'] })
  queryClient.invalidateQueries({ queryKey: ['activity'] })
}

export function useCreateAppointment() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: AppointmentPayload) =>
      appointmentService.create(payload).then((r) => r.data),
    onSuccess: () => invalidateAppointments(queryClient),
  })
}

export function useUpdateAppointment() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: AppointmentPayload }) =>
      appointmentService.update(id, payload).then((r) => r.data),
    onSuccess: () => invalidateAppointments(queryClient),
  })
}

export function useUpdateAppointmentStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      appointmentService.updateStatus(id, status).then((r) => r.data),
    onSuccess: () => invalidateAppointments(queryClient),
  })
}

export function useDeleteAppointment() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => appointmentService.remove(id),
    onSuccess: () => invalidateAppointments(queryClient),
  })
}
