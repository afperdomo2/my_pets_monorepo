<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconX } from '@tabler/icons-vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { CURRENCIES, EXPENSE_CATEGORIES, EXPENSE_CATEGORY_LABELS } from '@/constants/expense'
import { useGetPets } from '@/composables/usePets'
import { useCreateExpense, useUpdateExpense } from '@/composables/useExpenses'
import { todayLocalDate } from '@/composables/useMedications'
import type { Expense, ExpenseCategory } from '@/types/expense'
import { expenseSchema } from '@/schemas/expense'

const props = defineProps<{
  expense?: Expense | null
}>()

const emit = defineEmits<{ close: [] }>()

const createMutation = useCreateExpense()
const updateMutation = useUpdateExpense()
const { data: petsData } = useGetPets()
const pets = computed(() => petsData.value ?? [])

const description = ref('')
const amount = ref<number | ''>('')
const currency = ref('COP')
const category = ref<ExpenseCategory>('vet')
const date = ref<string | null>(todayLocalDate())
const petId = ref('')
const error = ref('')
const fieldErrors = ref<Record<string, string>>({})

const isEdit = computed(() => !!props.expense)
const isPending = computed(() =>
  isEdit.value ? updateMutation.isPending.value : createMutation.isPending.value,
)

watch(
  () => props.expense,
  (expense) => {
    if (expense) {
      description.value = expense.description
      amount.value = expense.amount_cents / 100
      currency.value = expense.currency
      category.value = expense.category
      date.value = expense.date.slice(0, 10)
      petId.value = expense.pet_id ?? ''
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  error.value = ''
  if (!description.value.trim()) {
    error.value = 'Ingresá una descripción'
    return
  }
  if (amount.value === '' || Number(amount.value) <= 0) {
    error.value = 'Ingresá un monto mayor a 0'
    return
  }
  if (!date.value) {
    error.value = 'Seleccioná una fecha'
    return
  }
  const payload = {
    description: description.value.trim(),
    amount_cents: Math.round(Number(amount.value) * 100),
    currency: currency.value,
    category: category.value,
    date: date.value,
    pet_id: petId.value || null,
  }
  fieldErrors.value = {}
  const parsed = expenseSchema.safeParse(payload)
  if (!parsed.success) {
    const next: Record<string, string> = {}
    for (const issue of parsed.error.issues) {
      const key = String(issue.path[0] ?? 'form')
      if (!next[key]) next[key] = issue.message
    }
    fieldErrors.value = next
    error.value = parsed.error.issues[0]?.message ?? 'Revisá los campos'
    return
  }
  try {
    if (props.expense) {
      await updateMutation.mutateAsync({ id: props.expense.id, payload: parsed.data })
    } else {
      await createMutation.mutateAsync(parsed.data)
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'No se pudo guardar el gasto'
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal" v-focus-trap aria-modal="true" role="dialog" :aria-label="isEdit ? 'Editar gasto' : 'Nuevo gasto'">
        <div class="modal-header">
          <div>
            <h2 class="modal-title">{{ isEdit ? 'Editar gasto' : 'Nuevo gasto' }}</h2>
            <p class="modal-subtitle">Registrá gastos veterinarios, alimentación y más</p>
          </div>
          <button type="button" class="modal-close" aria-label="Cerrar" @click="emit('close')">
            <IconX :size="18" :stroke-width="2.5" />
          </button>
        </div>
        <form class="modal-form" @submit.prevent="handleSubmit">
          <div class="field">
            <label class="field-label" for="expense-desc">Descripción</label>
            <input id="expense-desc" v-model="description" class="field-input" :aria-invalid="!!fieldErrors.description" placeholder="Ej. Consulta veterinaria" maxlength="200" />
            <p v-if="fieldErrors.description" class="field-error">{{ fieldErrors.description }}</p>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="expense-amount">Monto</label>
              <input id="expense-amount" v-model.number="amount" class="field-input" :aria-invalid="!!fieldErrors.amount_cents" type="number" min="0" step="0.01" placeholder="0.00" />
              <p v-if="fieldErrors.amount_cents" class="field-error">{{ fieldErrors.amount_cents }}</p>
            </div>
            <div class="field">
              <label class="field-label" for="expense-currency">Moneda</label>
              <select id="expense-currency" v-model="currency" class="field-input">
                <option v-for="c in CURRENCIES" :key="c" :value="c">{{ c }}</option>
              </select>
            </div>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="expense-category">Categoría</label>
              <select id="expense-category" v-model="category" class="field-input">
                <option v-for="c in EXPENSE_CATEGORIES" :key="c" :value="c">
                  {{ EXPENSE_CATEGORY_LABELS[c] }}
                </option>
              </select>
            </div>
            <div class="field">
              <label class="field-label">Fecha</label>
              <DatePicker :model-value="date" :max-date="new Date()" @update:model-value="date = $event" />
            </div>
          </div>

          <div class="field">
            <label class="field-label" for="expense-pet">Mascota <span class="field-hint">(opcional)</span></label>
            <select id="expense-pet" v-model="petId" class="field-input">
              <option value="">Sin mascota / gasto general</option>
              <option v-for="pet in pets" :key="pet.id" :value="pet.id">{{ pet.name }}</option>
            </select>
          </div>

          <p v-if="error" class="field-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancelar</button>
            <button type="submit" class="btn-primary" :disabled="isPending">
              {{ isEdit ? 'Guardar cambios' : 'Registrar gasto' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: var(--color-overlay);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}
.modal {
  background: var(--color-surface);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  width: 100%;
  max-width: 520px;
  max-height: 92vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border-light);
  background: var(--color-bg);
}
.modal-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
}
.modal-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.modal-close {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text-tertiary);
  cursor: pointer;
}
.modal-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-6);
  overflow-y: auto;
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--space-4);
}
.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.field-label {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.field-hint {
  font-weight: 400;
  color: var(--color-text-tertiary);
  font-size: var(--text-xs);
}
.field-input {
  width: 100%;
  padding: var(--space-2) var(--space-3);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  background: var(--color-surface);
  font-family: inherit;
}
.field-input:focus {
  outline: none;
  border-color: var(--color-accent);
}
.field-error {
  margin: 0;
  color: var(--color-error);
  font-size: var(--text-sm);
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
  padding-top: var(--space-2);
}
.btn-primary,
.btn-secondary {
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-primary {
  border: none;
  background: var(--color-accent);
  color: var(--color-text-inverse);
}
.btn-primary:disabled {
  opacity: 0.6;
  cursor: default;
}
.btn-secondary {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
@media (max-width: 520px) {
  .form-row {
    grid-template-columns: 1fr;
  }
}
</style>
