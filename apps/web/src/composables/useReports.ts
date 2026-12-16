import { computed, type Ref } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { reportService } from '@/services/reportService'
import type { CoverageReport, PetHealthReport } from '@/types/report'

export function usePreventiveCoverage() {
  const query = useQuery({
    queryKey: ['reports', 'coverage'],
    queryFn: () => reportService.getCoverage().then((r) => r.data),
    staleTime: 0,
  })

  const report = computed<CoverageReport | undefined>(() => query.data.value)
  const summary = computed(() => report.value?.summary)
  const pets = computed(() => report.value?.pets ?? [])

  return {
    report,
    summary,
    pets,
    isLoading: query.isLoading,
    isFetching: query.isFetching,
    isError: query.isError,
    error: query.error,
    refresh: query.refetch,
  }
}

export function usePetHealthReport(petId: Readonly<Ref<string>>) {
  const query = useQuery({
    queryKey: computed(() => ['reports', 'pet', petId.value]),
    queryFn: () => reportService.getPetHealthReport(petId.value).then((r) => r.data),
    enabled: computed(() => petId.value.length > 0),
    staleTime: 0,
  })

  return {
    report: computed<PetHealthReport | undefined>(() => query.data.value),
    isLoading: query.isLoading,
    isError: query.isError,
    error: query.error,
    refresh: query.refetch,
  }
}
