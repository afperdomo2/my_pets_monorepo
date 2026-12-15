import { z } from 'zod'

export const appointmentSchema = z.object({
  pet_id: z.string().min(1, 'Seleccioná una mascota'),
  title: z.string().trim().min(1, 'Indicá el motivo o título de la cita').max(150, 'Máximo 150 caracteres'),
  starts_at: z.string().min(1, 'Seleccioná fecha y hora'),
  duration_minutes: z
    .number()
    .int('La duración debe ser un número entero')
    .min(5, 'La duración mínima es de 5 minutos')
    .max(1440, 'La duración máxima es de 24 horas')
    .nullable()
    .optional(),
  vet_name: z.string().max(100).optional(),
  clinic: z.string().max(150).optional(),
  address: z.string().max(200).optional(),
  phone: z.string().max(30).optional(),
  reason: z.string().max(1000).optional(),
  notes: z.string().max(1000).optional(),
  status: z.enum(['scheduled', 'completed', 'cancelled']),
})
