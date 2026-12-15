import type {
  Appointment,
  AppointmentListResponse,
  AppointmentPayload,
  AppointmentResponse,
} from '@/types/appointment'
import type { PaginatedResponse } from '@/types/shared'
import { get, post, put, patch, del } from '@/services/http'

export const appointmentService = {
  list(params?: {
    page?: number
    perPage?: number
    petId?: string
    scope?: string
  }): Promise<PaginatedResponse<Appointment>> {
    const query = new URLSearchParams()
    if (params?.page) query.set('page', String(params.page))
    if (params?.perPage) query.set('per_page', String(params.perPage))
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.scope) query.set('scope', params.scope)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/appointments${suffix}`)
  },

  upcoming(limit = 5): Promise<AppointmentListResponse> {
    return get(`/appointments/upcoming?limit=${limit}`)
  },

  create(payload: AppointmentPayload): Promise<AppointmentResponse> {
    return post('/appointments', payload)
  },

  update(id: string, payload: AppointmentPayload): Promise<AppointmentResponse> {
    return put(`/appointments/${id}`, payload)
  },

  updateStatus(id: string, status: string): Promise<AppointmentResponse> {
    return patch(`/appointments/${id}/status`, { status })
  },

  remove(id: string): Promise<{ message: string }> {
    return del(`/appointments/${id}`)
  },
}
