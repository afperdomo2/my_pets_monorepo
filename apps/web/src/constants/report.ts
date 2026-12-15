/**
 * Constantes para el dominio de reportes.
 * Deben coincidir con los valores definidos en el backend:
 * apps/api/internal/domain/report/payload.go
 */

// ==================== ESTADOS DE ÍTEM ====================

export const CoverageItemStatus = {
  UpToDate: 'up_to_date',
  Overdue: 'overdue',
  Missing: 'missing',
} as const

export type CoverageItemStatusType =
  (typeof CoverageItemStatus)[keyof typeof CoverageItemStatus]

export const COVERAGE_ITEM_STATUS_LABELS: Record<CoverageItemStatusType, string> = {
  [CoverageItemStatus.UpToDate]: 'Al día',
  [CoverageItemStatus.Overdue]: 'Vencido',
  [CoverageItemStatus.Missing]: 'Sin registrar',
}

// ==================== ESTADOS DE MASCOTA ====================

export const PetCoverageStatus = {
  UpToDate: 'up_to_date',
  Overdue: 'overdue',
  Incomplete: 'incomplete',
  NoRequirements: 'no_requirements',
} as const

export type PetCoverageStatusType =
  (typeof PetCoverageStatus)[keyof typeof PetCoverageStatus]

export const PET_COVERAGE_STATUS_LABELS: Record<PetCoverageStatusType, string> = {
  [PetCoverageStatus.UpToDate]: 'Al día',
  [PetCoverageStatus.Overdue]: 'Con vencidos',
  [PetCoverageStatus.Incomplete]: 'Incompleto',
  [PetCoverageStatus.NoRequirements]: 'Sin esquema',
}

// ==================== HELPERS ====================

export function getCoverageItemStatusLabel(status: string): string {
  return (
    COVERAGE_ITEM_STATUS_LABELS[status as CoverageItemStatusType] ?? status
  )
}

export function getPetCoverageStatusLabel(status: string): string {
  return PET_COVERAGE_STATUS_LABELS[status as PetCoverageStatusType] ?? status
}
