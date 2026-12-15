import type {
  CareLogListResponse,
  CareLogPayload,
  CareLogResponse,
  CareTaskListResponse,
  CareTaskPayload,
  CareTaskResponse,
  TodayCareResponse,
} from '@/types/care'
import { get, post, put, del } from '@/services/http'

export const careService = {
  listTasks(params?: { petId?: string; active?: boolean }): Promise<CareTaskListResponse> {
    const query = new URLSearchParams()
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.active !== undefined) query.set('active', String(params.active))
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/care-tasks${suffix}`)
  },

  createTask(payload: CareTaskPayload): Promise<CareTaskResponse> {
    return post('/care-tasks', payload)
  },

  updateTask(id: string, payload: CareTaskPayload): Promise<CareTaskResponse> {
    return put(`/care-tasks/${id}`, payload)
  },

  removeTask(id: string): Promise<{ message: string }> {
    return del(`/care-tasks/${id}`)
  },

  today(date?: string): Promise<TodayCareResponse> {
    const suffix = date ? `?date=${date}` : ''
    return get(`/care-tasks/today${suffix}`)
  },

  listLogs(params?: { petId?: string; from?: string; to?: string }): Promise<CareLogListResponse> {
    const query = new URLSearchParams()
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.from) query.set('from', params.from)
    if (params?.to) query.set('to', params.to)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/care-logs${suffix}`)
  },

  createLog(payload: CareLogPayload): Promise<CareLogResponse> {
    return post('/care-logs', payload)
  },

  deleteLog(id: string): Promise<{ message: string }> {
    return del(`/care-logs/${id}`)
  },
}
