import { z } from 'zod'
import { PET_SIZE_VALUES } from '@/constants/petSize'
import { PET_SEX_VALUES } from '@/constants/petProfile'

// Convierte undefined/null a "" para que Zod siempre evalúe con sus propios mensajes
const str = z.preprocess((v) => v ?? '', z.string())

// Convierte cadenas vacías en undefined (campos opcionales)
const optionalText = (max: number) =>
  z.preprocess(
    (v) => (v == null || v === '' ? undefined : v),
    z.string().max(max).optional(),
  )

const optionalDate = z.preprocess(
  (v) => (v == null || v === '' ? undefined : v),
  z
    .string()
    .regex(/^\d{4}-\d{2}-\d{2}$/, 'Fecha inválida (YYYY-MM-DD)')
    .optional(),
)

const profileShape = {
  sex: z.preprocess(
    (v) => (v == null || v === '' ? undefined : v),
    z.enum(PET_SEX_VALUES).optional(),
  ),
  color: optionalText(50),
  sterilized: z.boolean().default(false),
  microchip_number: optionalText(50),
  microchip_date: optionalDate,
  allergies: optionalText(2000),
  chronic_conditions: optionalText(2000),
  notes: optionalText(2000),
  vet_name: optionalText(100),
  vet_clinic: optionalText(150),
  vet_phone: optionalText(30),
  emergency_contact_name: optionalText(100),
  emergency_contact_phone: optionalText(30),
  insurance_provider: optionalText(100),
  insurance_policy: optionalText(100),
}

const SPECIES = ['dog', 'cat', 'bird', 'rabbit', 'fish', 'other'] as const

// Schema compartido de campos comunes para crear
const basePetSchema = z.object({
  name: str.pipe(z.string().min(1, 'El nombre es obligatorio').max(100)),
  species: str.pipe(z.string().min(1, 'La especie es obligatoria')).refine(
    (v) => (SPECIES as readonly string[]).includes(v),
    { message: 'Especie no válida' },
  ),
  breed: z.string().max(100).optional(),
  birth_date: str.pipe(z.string().min(1, 'La fecha de nacimiento es obligatoria')),
  birth_date_exact: z.boolean(),
  size: z.enum(PET_SIZE_VALUES).optional(),
  ...profileShape,
})

// Schema para editar mascota — sin species (no se puede cambiar), sin peso ni etapa de vida
const basePetUpdateSchema = z.object({
  name: str.pipe(z.string().min(1, 'El nombre es obligatorio').max(100)),
  breed: z.string().max(100).optional(),
  birth_date: str.pipe(z.string().min(1, 'La fecha de nacimiento es obligatoria')),
  birth_date_exact: z.boolean(),
  size: z.enum(PET_SIZE_VALUES).optional(),
  ...profileShape,
})

// Schema para crear mascota — incluye peso + validación condicional de size
export const createPetSchema = basePetSchema
  .extend({
    weight_grams: z
      .number({ invalid_type_error: 'El peso debe ser un número' })
      .int('El peso debe ser un número entero')
      .min(1, 'El peso debe ser mayor a 0')
      .optional(),
  })
  .superRefine((data, ctx) => {
    if (data.species === 'dog' && !data.size) {
      ctx.addIssue({
        code: z.ZodIssueCode.custom,
        message: 'El tamaño es obligatorio para perros',
        path: ['size'],
      })
    }
  })

// Schema para editar mascota — sin species (no se puede cambiar), sin peso ni etapa de vida
export const updatePetSchema = basePetUpdateSchema

export type CreatePetFormValues = z.infer<typeof createPetSchema>
export type UpdatePetFormValues = z.infer<typeof updatePetSchema>
