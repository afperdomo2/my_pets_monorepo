import type { PetSize } from '@/constants/petSize'
import type { LifeStage } from '@/constants/lifeStage'
import type { ApiResponse, PaginatedResponse } from '@/types/shared'

/**
 * Mascota completa devuelta por la API.
 */
export interface Pet {
  id: string
  user_id: string
  name: string
  species: string
  breed: string
  birth_date: string        // ISO "YYYY-MM-DDT..." from Go time.Time
  birth_date_exact: boolean
  weight_grams: number | null
  life_stage: LifeStage | null // null for non-dog/cat species
  size: PetSize | null      // null for non-dog species
  sex: 'male' | 'female' | 'unknown' | null
  color: string | null
  sterilized: boolean
  microchip_number: string | null
  microchip_date: string | null
  allergies: string | null
  chronic_conditions: string | null
  notes: string | null
  vet_name: string | null
  vet_clinic: string | null
  vet_phone: string | null
  emergency_contact_name: string | null
  emergency_contact_phone: string | null
  insurance_provider: string | null
  insurance_policy: string | null
  created_at: string
  updated_at: string
}

/** Campos opcionales del perfil ampliado compartidos entre create y update. */
export interface PetProfileFields {
  sex?: 'male' | 'female' | 'unknown'
  color?: string
  sterilized?: boolean
  microchip_number?: string
  microchip_date?: string
  allergies?: string
  chronic_conditions?: string
  notes?: string
  vet_name?: string
  vet_clinic?: string
  vet_phone?: string
  emergency_contact_name?: string
  emergency_contact_phone?: string
  insurance_provider?: string
  insurance_policy?: string
}

/**
 * Payload para crear una mascota.
 */
export interface CreatePetPayload extends PetProfileFields {
  name: string
  species: string
  breed?: string
  birth_date: string        // "YYYY-MM-DD"
  birth_date_exact: boolean
  weight_grams?: number     // grams, only at creation
  life_stage?: LifeStage    // only at creation, only dog/cat
  size?: PetSize            // required when species === 'dog'
}

/**
 * Payload para actualizar una mascota.
 * Species se excluye intencionalmente — no se puede cambiar después de creación.
 * Weight_grams y life_stage se excluyen — se calculan automáticamente.
 */
export interface UpdatePetPayload extends PetProfileFields {
  name: string
  breed?: string
  birth_date: string
  birth_date_exact: boolean
  size?: PetSize            // required when species === 'dog'; null/absent for others
}

// Re-exportar tipos compartidos para compatibilidad
export type { ApiResponse, PaginatedResponse }
