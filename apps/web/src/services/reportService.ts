import type {
  CoverageReportResponse,
  PetHealthReportResponse,
} from '@/types/report'
import { get } from '@/services/http'

export const reportService = {
  getCoverage(): Promise<CoverageReportResponse> {
    return get('/reports/coverage')
  },

  getPetHealthReport(petId: string): Promise<PetHealthReportResponse> {
    return get(`/reports/pets/${petId}`)
  },
}
