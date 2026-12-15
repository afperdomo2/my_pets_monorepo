import type { ApiResponse } from '@/types/shared'

/** Medición de peso devuelta por la API. */
export interface WeightEntry {
  id: string
  pet_id: string
  user_id: string
  weight_grams: number
  measured_at: string
  notes: string | null
  created_at: string
  updated_at: string
}

export interface WeightPayload {
  weight_grams: number
  measured_at: string
  notes?: string
}

export type WeightListResponse = ApiResponse<WeightEntry[]>
export type WeightEntryResponse = ApiResponse<WeightEntry>
