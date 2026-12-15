import type {
  CoverageItemStatusType,
  PetCoverageStatusType,
} from '@/constants/report'
import type { ApiResponse } from '@/types/shared'

/**
 * Resumen de cobertura preventiva del usuario.
 * Refleja exactamente CoverageSummary del backend Go.
 */
export interface CoverageSummary {
  total_pets: number
  up_to_date_pets: number
  pets_with_overdue: number
  pets_with_missing: number
  total_required_items: number
  up_to_date_items: number
  overdue_items: number
  missing_items: number
}

/**
 * Estado de un ítem obligatorio del catálogo para una mascota.
 */
export interface CoverageItem {
  health_catalog_id: string
  name: string
  category: string
  frequency_months: number | null
  status: CoverageItemStatusType
  record_id: string | null
  last_applied_date: string | null
  next_due_date: string | null
}

/**
 * Cobertura preventiva de una mascota.
 */
export interface PetCoverage {
  pet_id: string
  pet_name: string
  species: string
  breed: string
  status: PetCoverageStatusType
  total_required: number
  up_to_date_count: number
  overdue_count: number
  missing_count: number
  items: CoverageItem[]
}

/**
 * Respuesta de GET /api/v1/reports/coverage.
 */
export interface CoverageReport {
  summary: CoverageSummary
  pets: PetCoverage[]
}

/**
 * Datos básicos de la mascota para el informe de salud.
 */
export interface ReportPetInfo {
  id: string
  name: string
  species: string
  breed: string
  birth_date: string
  birth_date_exact: boolean
  weight_grams: number | null
  life_stage: string | null
  size: string | null
  sex: string | null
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

/** Medición de peso dentro del informe. */
export interface ReportWeight {
  id: string
  weight_grams: number
  measured_at: string
  notes: string | null
}

/** Medicamento o tratamiento dentro del informe. */
export interface ReportMedication {
  id: string
  name: string
  dose: string
  route: string
  frequency_type: string
  interval_value: number | null
  times: string[]
  start_date: string
  end_date: string | null
  status: string
  reason: string | null
  prescriber: string | null
  instructions: string | null
}

/**
 * Aplicación de dosis dentro del informe.
 */
export interface ReportApplication {
  id: string
  application_date: string
  notes: string | null
}

/**
 * Registro de vacuna o desparasitación dentro del informe.
 */
export interface ReportHealthRecord {
  id: string
  category: string
  name: string
  application_date: string
  last_dose_date: string | null
  next_dose_date: string | null
  notes: string | null
  total_doses: number | null
  applied_doses_count: number
  applications: ReportApplication[]
}

/**
 * Resultado de un parámetro de examen.
 */
export interface ReportExamResult {
  id: string
  parameter_name: string
  value: string
  unit: string | null
}

/**
 * Examen veterinario con resultados dentro del informe.
 */
export interface ReportExam {
  id: string
  name: string
  reason: string | null
  status: string
  scheduled_date: string | null
  completed_date: string | null
  notes: string | null
  results: ReportExamResult[]
}

/**
 * Respuesta de GET /api/v1/reports/pets/:pet_id.
 */
export interface PetHealthReport {
  owner_name: string
  pet: ReportPetInfo
  generated_at: string
  coverage: PetCoverage
  health_records: ReportHealthRecord[]
  exams: ReportExam[]
  weights: ReportWeight[]
  medications: ReportMedication[]
}

export type CoverageReportResponse = ApiResponse<CoverageReport>
export type PetHealthReportResponse = ApiResponse<PetHealthReport>
