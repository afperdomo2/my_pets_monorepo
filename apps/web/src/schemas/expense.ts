import { z } from 'zod'

export const expenseSchema = z.object({
  description: z.string().trim().min(1, 'Ingresá una descripción').max(200, 'Máximo 200 caracteres'),
  amount_cents: z.number().int().positive('Ingresá un monto mayor a 0'),
  currency: z.string().length(3, 'Moneda inválida'),
  category: z.enum(['vet', 'food', 'medicine', 'grooming', 'insurance', 'accessories', 'other']),
  date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, 'Seleccioná una fecha válida'),
  pet_id: z.string().nullable().optional(),
})
