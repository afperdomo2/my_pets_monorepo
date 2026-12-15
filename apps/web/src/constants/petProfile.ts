/**
 * Constantes del perfil ampliado de mascota.
 * Deben coincidir con los valores aceptados por el backend.
 */

export const PET_SEX_VALUES = ['male', 'female', 'unknown'] as const
export type PetSex = (typeof PET_SEX_VALUES)[number]

export const PET_SEX_LABELS: Record<PetSex, string> = {
  male: 'Macho',
  female: 'Hembra',
  unknown: 'Desconocido',
}

export const PET_SEX_OPTIONS = PET_SEX_VALUES.map((value) => ({
  value,
  label: PET_SEX_LABELS[value],
}))

export function getPetSexLabel(value?: string | null): string {
  if (!value) return '—'
  return PET_SEX_LABELS[value as PetSex] ?? value
}
