import type {
  MedicationListResponse,
  MedicationLogListResponse,
  MedicationLogPayload,
  MedicationLogResponse,
  MedicationPayload,
  MedicationResponse,
  TodayMedicationsResponse,
} from '@/types/medication'
import { get, post, put, patch, del } from '@/services/http'

export const medicationService = {
  list(params?: { petId?: string; status?: string }): Promise<MedicationListResponse> {
    const query = new URLSearchParams()
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.status) query.set('status', params.status)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/medications${suffix}`)
  },

  getById(id: string): Promise<MedicationResponse> {
    return get(`/medications/${id}`)
  },

  create(payload: MedicationPayload): Promise<MedicationResponse> {
    return post('/medications', payload)
  },

  update(id: string, payload: MedicationPayload): Promise<MedicationResponse> {
    return put(`/medications/${id}`, payload)
  },

  updateStatus(id: string, status: string): Promise<MedicationResponse> {
    return patch(`/medications/${id}/status`, { status })
  },

  remove(id: string): Promise<{ message: string }> {
    return del(`/medications/${id}`)
  },

  today(date?: string): Promise<TodayMedicationsResponse> {
    const suffix = date ? `?date=${date}` : ''
    return get(`/medications/today${suffix}`)
  },

  listLogs(medicationId: string): Promise<MedicationLogListResponse> {
    return get(`/medications/${medicationId}/logs`)
  },

  createLog(medicationId: string, payload: MedicationLogPayload): Promise<MedicationLogResponse> {
    return post(`/medications/${medicationId}/logs`, payload)
  },

  deleteLog(logId: string): Promise<{ message: string }> {
    return del(`/medication-logs/${logId}`)
  },
}
