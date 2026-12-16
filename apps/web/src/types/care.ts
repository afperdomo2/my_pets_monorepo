import type { ApiResponse } from '@/types/shared'

export type CareCategory = 'feeding' | 'walk' | 'hygiene' | 'grooming' | 'training' | 'other'
export type CareFrequency = 'daily' | 'every_days' | 'weekly'

export interface CareTask {
  id: string
  pet_id: string
  user_id: string
  title: string
  category: CareCategory
  frequency_type: CareFrequency
  interval_value: number | null
  weekdays: number[]
  times: string[]
  notes: string | null
  active: boolean
  created_at: string
  updated_at: string
}

export interface CareTaskPayload {
  pet_id?: string
  title: string
  category?: CareCategory
  frequency_type: CareFrequency
  interval_value?: number | null
  weekdays?: number[]
  times: string[]
  notes?: string
  active?: boolean
}

export interface CareLog {
  id: string
  task_id: string
  pet_id: string
  user_id: string
  scheduled_date: string
  scheduled_time: string
  status: 'done' | 'skipped'
  completed_at: string
  notes: string | null
  created_at: string
  updated_at: string
}

export interface CareLogPayload {
  task_id: string
  scheduled_date: string
  scheduled_time: string
  status: 'done' | 'skipped'
  notes?: string
}

export interface TodayTask {
  task_id: string
  pet_id: string
  pet_name: string
  title: string
  category: CareCategory
  scheduled_time: string
  status: 'pending' | 'done' | 'skipped' | 'missed'
  log_id: string | null
  completed_at: string | null
  notes: string | null
  task_notes: string | null
}

export interface TodayCare {
  date: string
  tasks: TodayTask[]
}

export type CareTaskResponse = ApiResponse<CareTask>
export type CareTaskListResponse = ApiResponse<CareTask[]>
export type CareLogResponse = ApiResponse<CareLog>
export type CareLogListResponse = ApiResponse<CareLog[]>
export type TodayCareResponse = ApiResponse<TodayCare>
