import type { ActivityReport } from '@/types/activity'
import { get } from '@/services/http'

export const activityService = {
  list(params?: {
    page?: number
    perPage?: number
    petId?: string
    type?: string
  }): Promise<ActivityReport> {
    const query = new URLSearchParams()
    if (params?.page) query.set('page', String(params.page))
    if (params?.perPage) query.set('per_page', String(params.perPage))
    if (params?.petId) query.set('pet_id', params.petId)
    if (params?.type) query.set('type', params.type)
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get(`/activity${suffix}`)
  },
}
