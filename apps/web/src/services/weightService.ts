import type { WeightEntry, WeightEntryResponse, WeightListResponse, WeightPayload } from '@/types/weight'
import { get, post, put, del } from '@/services/http'

export const weightService = {
  listByPet(petId: string): Promise<WeightListResponse> {
    return get(`/pets/${petId}/weights`)
  },

  create(petId: string, payload: WeightPayload): Promise<WeightEntryResponse> {
    return post(`/pets/${petId}/weights`, payload)
  },

  update(id: string, payload: WeightPayload): Promise<WeightEntryResponse> {
    return put(`/weights/${id}`, payload)
  },

  remove(id: string): Promise<{ message: string }> {
    return del(`/weights/${id}`)
  },
}

export type { WeightEntry }
