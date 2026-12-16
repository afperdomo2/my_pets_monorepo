import { computed, type Ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { activityService } from '@/services/activityService'

export function useActivityFeed(params: {
  page?: Ref<number>
  perPage?: Ref<number>
  petId?: Ref<string>
  type?: Ref<string>
}) {
  const query = useQuery({
    queryKey: computed(() => [
      'activity',
      {
        page: params.page?.value ?? 1,
        perPage: params.perPage?.value ?? 10,
        petId: params.petId?.value ?? '',
        type: params.type?.value ?? '',
      },
    ]),
    queryFn: () =>
      activityService.list({
        page: params.page?.value,
        perPage: params.perPage?.value,
        petId: params.petId?.value || undefined,
        type: params.type?.value || undefined,
      }),
    staleTime: 0,
  })

  return {
    report: computed(() => query.data.value),
    items: computed(() => query.data.value?.data ?? []),
    total: computed(() => query.data.value?.total ?? 0),
    totalPages: computed(() => query.data.value?.total_pages ?? 0),
    isLoading: query.isLoading,
    isFetching: query.isFetching,
    isError: query.isError,
    error: query.error,
    refetch: query.refetch,
  }
}
