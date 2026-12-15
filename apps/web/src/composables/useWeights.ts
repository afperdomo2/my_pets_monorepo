import { computed, type Ref } from 'vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { weightService } from '@/services/weightService'
import type { WeightPayload } from '@/types/weight'

export function useWeightEntries(petId: Ref<string>) {
  return useQuery({
    queryKey: computed(() => ['weights', petId.value]),
    queryFn: () => weightService.listByPet(petId.value).then((r) => r.data),
    enabled: computed(() => petId.value.length > 0),
    staleTime: 0,
  })
}

export function useCreateWeight(petId: Ref<string>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: WeightPayload) =>
      weightService.create(petId.value, payload).then((r) => r.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['weights', petId.value] })
      queryClient.invalidateQueries({ queryKey: ['pets'] })
      queryClient.invalidateQueries({ queryKey: ['reports'] })
    },
  })
}

export function useUpdateWeight(petId: Ref<string>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: WeightPayload }) =>
      weightService.update(id, payload).then((r) => r.data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['weights', petId.value] })
      queryClient.invalidateQueries({ queryKey: ['pets'] })
      queryClient.invalidateQueries({ queryKey: ['reports'] })
    },
  })
}

export function useDeleteWeight(petId: Ref<string>) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => weightService.remove(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['weights', petId.value] })
      queryClient.invalidateQueries({ queryKey: ['pets'] })
      queryClient.invalidateQueries({ queryKey: ['reports'] })
    },
  })
}
