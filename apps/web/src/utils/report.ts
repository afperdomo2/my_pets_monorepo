/**
 * Utilidades puras para reportes.
 */

/**
 * Calcula el porcentaje de cobertura redondeado.
 * Devuelve null cuando no hay ítems requeridos (evita división por cero).
 */
export function calculateCoveragePercent(upToDate: number, total: number): number | null {
  if (total <= 0) return null
  return Math.round((upToDate / total) * 100)
}

/**
 * Formatea el progreso de dosis de un registro de salud.
 * Ej: "1/2 dosis" o "3 aplicadas".
 */
export function formatDoseProgress(applied: number, total: number | null): string {
  if (total === null) {
    return `${applied} ${applied === 1 ? 'aplicada' : 'aplicadas'}`
  }
  return `${applied}/${total} dosis`
}

/**
 * Formatea la frecuencia del catálogo en meses.
 */
export function formatFrequency(months: number | null): string {
  if (months === null) return 'Dosis única'
  if (months === 1) return 'Mensual'
  if (months === 12) return 'Anual'
  return `Cada ${months} meses`
}
