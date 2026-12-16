/**
 * Utilidades para registros de salud (health records).
 * Funciones puras, sin dependencias de Vue.
 * 
 * Nota: Las funciones relacionadas con status fueron eliminadas
 * ya que el campo status fue removido de health_records.
 */

import type { HealthCatalogCategoryType } from '@/constants/healthRecord'
import type { HealthRecord } from '@/types'
import {
  HEALTH_CATALOG_CATEGORY_LABELS,
  HEALTH_CATALOG_CATEGORY_ICONS,
} from '@/constants/healthRecord'

/**
 * Obtiene el label en español para una categoría de registro de salud.
 * @param category - La categoría del registro
 * @returns Label en español
 */
export function getHealthCatalogCategoryLabel(category: HealthCatalogCategoryType | string): string {
  return HEALTH_CATALOG_CATEGORY_LABELS[category as HealthCatalogCategoryType] ?? category
}

/**
 * Obtiene el icono/emoji para una categoría de registro de salud.
 * @param category - La categoría del registro
 * @returns Icono/emoji para UI
 */
export function getHealthCatalogCategoryIcon(category: HealthCatalogCategoryType | string): string {
  return HEALTH_CATALOG_CATEGORY_ICONS[category as HealthCatalogCategoryType] ?? '📋'
}

/**
 * Verifica si un registro de salud está vencido.
 * Un registro está vencido si:
 * - Su next_dose_date es anterior a hoy
 * - No tiene application_date
 * @param nextDoseDate - Fecha de próxima dosis (ISO string)
 * @param applicationDate - Fecha de aplicación (ISO string)
 * @returns true si está vencido
 */
export function isOverdue(nextDoseDate: string | null, applicationDate?: string | null): boolean {
  if (!nextDoseDate || applicationDate) return false

  const due = new Date(nextDoseDate)
  const now = new Date()

  // Comparar solo fechas (sin horas)
  due.setUTCHours(0, 0, 0, 0)
  now.setUTCHours(0, 0, 0, 0)

  return due < now
}

/**
 * Calcula los días restantes hasta la fecha de vencimiento.
 * @param nextDoseDate - Fecha de próxima dosis (ISO string)
 * @returns Número de días restantes (negativo si ya venció)
 */
export function daysUntilDue(nextDoseDate: string | null): number {
  if (!nextDoseDate) return 0
  
  const due = new Date(nextDoseDate)
  const now = new Date()

  due.setUTCHours(0, 0, 0, 0)
  now.setUTCHours(0, 0, 0, 0)

  const diffMs = due.getTime() - now.getTime()
  return Math.ceil(diffMs / (1000 * 60 * 60 * 24))
}

/**
 * Verifica si un registro es urgente (vence en menos de 7 días).
 */
export function isUrgent(nextDoseDate: string | null, applicationDate?: string | null): boolean {
  if (!nextDoseDate || applicationDate) return false
  
  const days = daysUntilDue(nextDoseDate)
  return days >= 0 && days <= 7
}

/**
 * Formatea un mensaje de estado para la fecha de próxima dosis.
 * @param nextDoseDate - Fecha de próxima dosis (ISO string)
 * @param applicationDate - Fecha de aplicación (ISO string)
 * @returns Mensaje descriptivo
 */
export function getNextDoseDateStatusMessage(nextDoseDate: string | null, applicationDate?: string | null): string {
  if (applicationDate) {
    return 'Completado'
  }

  if (!nextDoseDate) {
    return 'Sin programar'
  }

  const days = daysUntilDue(nextDoseDate)

  if (days < 0) {
    return `Vencido hace ${Math.abs(days)} ${Math.abs(days) === 1 ? 'día' : 'días'}`
  }

  if (days === 0) {
    return 'Vence hoy'
  }

  if (days === 1) {
    return 'Vence mañana'
  }

  if (days <= 7) {
    return `Vence en ${days} ${days === 1 ? 'día' : 'días'}`
  }

  return `Vence el ${new Date(nextDoseDate).toLocaleDateString('es-ES', {
    day: 'numeric',
    month: 'short',
  })}`
}

// ── Utilidades para las cards de registros de salud ──────────────────

type DoseFields = Pick<HealthRecord, 'total_doses' | 'applied_doses_count'>

/** Días de anticipación para considerar una próxima dosis como "próxima". */
const UPCOMING_DOSE_DAYS = 30

/** Máximo de dosis para las que se dibuja el indicador visual de puntos. */
const MAX_DOSE_DOTS = 10

const MS_PER_DAY = 24 * 60 * 60 * 1000

const INTERNAL_DEWORMING_KEYWORDS = [
  'pastilla',
  'oral',
  'giardia',
  'nematodos',
  'céstodos',
  'cestodos',
]

/** Estados posibles del cálculo de la próxima dosis. */
export const NextDoseStatus = {
  Overdue: 'overdue',
  Upcoming: 'upcoming',
  UpToDate: 'up-to-date',
  None: 'none',
} as const

export type NextDoseStatusType = (typeof NextDoseStatus)[keyof typeof NextDoseStatus]

export type NextDoseTone = 'success' | 'warning' | 'danger' | 'neutral'

export interface NextDoseStatusInfo {
  status: NextDoseStatusType
  tone: NextDoseTone
  label: string
  hint: string | null
}

/**
 * Devuelve el texto de dosis aplicadas/totales.
 * Ej: "Única" | "2 de 3" | "1"
 */
export function formatDosesText(record: DoseFields): string {
  if (record.total_doses === 1) return 'Única'
  const applied = record.applied_doses_count ?? 0
  if (record.total_doses) {
    return `${applied} de ${record.total_doses}`
  }
  return String(applied)
}

/**
 * Indica si se puede registrar una nueva aplicación de dosis.
 */
export function canApplyDose(record: DoseFields): boolean {
  if (record.total_doses === 1) return false
  if (record.total_doses && record.applied_doses_count >= record.total_doses) return false
  return true
}

/**
 * Genera la secuencia visual de dosis (true = aplicada).
 * No dibuja puntos si la pauta es única, no tiene total o es demasiado larga.
 */
export function getDoseProgress(record: DoseFields): boolean[] {
  const total = record.total_doses
  if (!total || total <= 1 || total > MAX_DOSE_DOTS) return []
  const applied = Math.min(Math.max(record.applied_doses_count ?? 0, 0), total)
  return Array.from({ length: total }, (_, index) => index < applied)
}

/**
 * Heurística para distinguir desparasitación interna de externa por nombre.
 */
export function isInternalDeworming(name: string): boolean {
  const lower = name.toLowerCase()
  return INTERNAL_DEWORMING_KEYWORDS.some(keyword => lower.includes(keyword))
}

function parseDateOnlyUtc(dateStr: string): number | null {
  const datePart = dateStr.split('T')[0] ?? ''
  const [year, month, day] = datePart.split('-').map(Number)
  if (!year || !month || !day) return null
  return Date.UTC(year, month - 1, day)
}

function formatDayCount(days: number): string {
  return days === 1 ? '1 día' : `${days} días`
}

/**
 * Calcula el estado de la próxima dosis comparando con la fecha local actual.
 * - Vencida: la fecha pasó
 * - Próxima: vence hoy o dentro de los próximos 30 días
 * - Al día: vence en más de 30 días
 * - Sin próxima dosis: no hay fecha válida
 */
export function getNextDoseStatus(
  nextDoseDate: string | null,
  now: Date = new Date(),
): NextDoseStatusInfo {
  const empty: NextDoseStatusInfo = {
    status: NextDoseStatus.None,
    tone: 'neutral',
    label: 'Sin próxima dosis',
    hint: null,
  }

  if (!nextDoseDate) return empty

  const target = parseDateOnlyUtc(nextDoseDate)
  if (target === null) return empty

  const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate())
  const diffDays = Math.round((target - today) / MS_PER_DAY)

  if (diffDays < 0) {
    const overdueDays = Math.abs(diffDays)
    return {
      status: NextDoseStatus.Overdue,
      tone: 'danger',
      label: 'Vencida',
      hint: `hace ${formatDayCount(overdueDays)}`,
    }
  }

  if (diffDays === 0) {
    return {
      status: NextDoseStatus.Upcoming,
      tone: 'warning',
      label: 'Próxima',
      hint: 'hoy',
    }
  }

  if (diffDays <= UPCOMING_DOSE_DAYS) {
    return {
      status: NextDoseStatus.Upcoming,
      tone: 'warning',
      label: 'Próxima',
      hint: diffDays === 1 ? 'mañana' : `en ${formatDayCount(diffDays)}`,
    }
  }

  return {
    status: NextDoseStatus.UpToDate,
    tone: 'success',
    label: 'Al día',
    hint: null,
  }
}
