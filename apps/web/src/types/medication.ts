import type { ApiResponse } from '@/types/shared'

export type MedicationRoute = 'oral' | 'topical' | 'injection' | 'other'
export type MedicationFrequency = 'daily' | 'every_days' | 'as_needed'
export type MedicationStatus = 'active' | 'paused' | 'finished'

export interface Medication {
  id: string
  pet_id: string
  user_id: string
  name: string
  dose: string
  route: MedicationRoute
  frequency_type: MedicationFrequency
  interval_value: number | null
  times: string[]
  start_date: string
  end_date: string | null
  status: MedicationStatus
  reason: string | null
  prescriber: string | null
  instructions: string | null
  created_at: string
  updated_at: string
}

export interface MedicationPayload {
  pet_id?: string
  name: string
  dose: string
  route?: MedicationRoute
  frequency_type: MedicationFrequency
  interval_value?: number | null
  times?: string[]
  start_date: string
  end_date?: string | null
  reason?: string
  prescriber?: string
  instructions?: string
}

export interface MedicationLog {
  id: string
  medication_id: string
  pet_id: string
  user_id: string
  scheduled_date: string
  scheduled_time: string
  status: 'given' | 'skipped'
  administered_at: string
  notes: string | null
  created_at: string
  updated_at: string
}

export interface TodayDose {
  medication_id: string
  pet_id: string
  pet_name: string
  name: string
  dose: string
  route: string
  scheduled_time: string
  status: 'pending' | 'given' | 'skipped' | 'missed'
  log_id: string | null
  administered_at: string | null
  notes: string | null
  instructions: string | null
}

export interface MedicationSummary {
  id: string
  pet_id: string
  pet_name: string
  name: string
  dose: string
  route: string
  instructions: string | null
  times: string[]
}

export interface TodayMedications {
  date: string
  doses: TodayDose[]
  as_needed: MedicationSummary[]
}

export interface MedicationLogPayload {
  scheduled_date: string
  scheduled_time: string
  status: 'given' | 'skipped'
  notes?: string
}

export type MedicationResponse = ApiResponse<Medication>
export type MedicationListResponse = ApiResponse<Medication[]>
export type MedicationLogResponse = ApiResponse<MedicationLog>
export type MedicationLogListResponse = ApiResponse<MedicationLog[]>
export type TodayMedicationsResponse = ApiResponse<TodayMedications>
