export type ActivityType =
  | 'pet'
  | 'weight'
  | 'health_record'
  | 'vaccine_application'
  | 'exam'
  | 'medication_log'
  | 'care_log'
  | 'expense'
  | 'appointment'

export interface ActivityItem {
  id: string
  type: ActivityType
  action: string
  title: string
  description: string | null
  pet_id: string | null
  pet_name: string | null
  occurred_at: string
}

/** Respuesta paginada del feed (misma forma que PaginatedResponse). */
export interface ActivityReport {
  data: ActivityItem[]
  total: number
  page: number
  per_page: number
  total_pages: number
}
