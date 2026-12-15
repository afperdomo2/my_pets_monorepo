import type { ApiResponse } from '@/types/shared'

export type AppointmentStatus = 'scheduled' | 'completed' | 'cancelled'

export interface Appointment {
  id: string
  user_id: string
  pet_id: string
  title: string
  vet_name: string | null
  clinic: string | null
  address: string | null
  phone: string | null
  starts_at: string
  duration_minutes: number | null
  reason: string | null
  notes: string | null
  status: AppointmentStatus
  created_at: string
  updated_at: string
}

export interface AppointmentPayload {
  pet_id: string
  title: string
  vet_name?: string
  clinic?: string
  address?: string
  phone?: string
  starts_at: string
  duration_minutes?: number | null
  reason?: string
  notes?: string
  status?: AppointmentStatus
}

export type AppointmentResponse = ApiResponse<Appointment>
export type AppointmentListResponse = ApiResponse<Appointment[]>
