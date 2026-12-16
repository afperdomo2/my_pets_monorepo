import type {
  MedicationFrequency,
  MedicationRoute,
  MedicationStatus,
} from '@/types/medication'

export const MEDICATION_ROUTES = ['oral', 'topical', 'injection', 'other'] as const
export const MEDICATION_ROUTE_LABELS: Record<MedicationRoute, string> = {
  oral: 'Oral',
  topical: 'Tópico',
  injection: 'Inyectable',
  other: 'Otro',
}

export const MEDICATION_FREQUENCIES = ['daily', 'every_days', 'as_needed'] as const
export const MEDICATION_FREQUENCY_LABELS: Record<MedicationFrequency, string> = {
  daily: 'Diario',
  every_days: 'Cada N días',
  as_needed: 'A demanda',
}

export const MEDICATION_STATUSES = ['active', 'paused', 'finished'] as const
export const MEDICATION_STATUS_LABELS: Record<MedicationStatus, string> = {
  active: 'Activo',
  paused: 'Pausado',
  finished: 'Finalizado',
}

export const DOSE_STATUS_LABELS: Record<string, string> = {
  pending: 'Pendiente',
  given: 'Administrado',
  skipped: 'Omitido',
  missed: 'Vencido',
}

export function getMedicationRouteLabel(route: string): string {
  return MEDICATION_ROUTE_LABELS[route as MedicationRoute] ?? route
}

export function getMedicationStatusLabel(status: string): string {
  return MEDICATION_STATUS_LABELS[status as MedicationStatus] ?? status
}

export function describeMedicationSchedule(med: {
  frequency_type: string
  interval_value: number | null
  times: string[]
}): string {
  const times = med.times?.length ? ` · ${med.times.join(', ')}` : ''
  switch (med.frequency_type) {
    case 'daily':
      return `Todos los días${times}`
    case 'every_days':
      return `Cada ${med.interval_value ?? '?'} días${times}`
    case 'as_needed':
      return 'A demanda (sin horario fijo)'
    default:
      return times
  }
}
