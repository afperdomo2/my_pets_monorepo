import type { CareCategory, CareFrequency } from '@/types/care'

export const CARE_CATEGORIES = ['feeding', 'walk', 'hygiene', 'grooming', 'training', 'other'] as const
export const CARE_CATEGORY_LABELS: Record<CareCategory, string> = {
  feeding: 'Alimentación',
  walk: 'Paseo',
  hygiene: 'Higiene',
  grooming: 'Peluquería',
  training: 'Entrenamiento',
  other: 'Otro',
}

export const CARE_FREQUENCIES = ['daily', 'every_days', 'weekly'] as const
export const CARE_FREQUENCY_LABELS: Record<CareFrequency, string> = {
  daily: 'Diario',
  every_days: 'Cada N días',
  weekly: 'Semanal',
}

export const WEEKDAY_OPTIONS = [
  { value: 1, label: 'Lun' },
  { value: 2, label: 'Mar' },
  { value: 3, label: 'Mié' },
  { value: 4, label: 'Jue' },
  { value: 5, label: 'Vie' },
  { value: 6, label: 'Sáb' },
  { value: 0, label: 'Dom' },
] as const

export function getCareCategoryLabel(category: string): string {
  return CARE_CATEGORY_LABELS[category as CareCategory] ?? category
}

export function getCareFrequencyLabel(frequency: string): string {
  return CARE_FREQUENCY_LABELS[frequency as CareFrequency] ?? frequency
}

export function describeCareSchedule(task: {
  frequency_type: string
  interval_value: number | null
  weekdays: number[]
  times: string[]
}): string {
  const times = task.times?.length ? ` · ${task.times.join(', ')}` : ''
  if (task.frequency_type === 'daily') return `Todos los días${times}`
  if (task.frequency_type === 'every_days') {
    return `Cada ${task.interval_value ?? '?'} días${times}`
  }
  if (task.frequency_type === 'weekly') {
    const days = (task.weekdays ?? [])
      .map((d) => WEEKDAY_OPTIONS.find((o) => o.value === d)?.label ?? '')
      .filter(Boolean)
      .join(', ')
    return `${days || 'Semanal'}${times}`
  }
  return times
}

export function careFrequencyToApi(value: string): CareFrequency {
  return (CARE_FREQUENCIES.includes(value as CareFrequency) ? value : 'daily') as CareFrequency
}
