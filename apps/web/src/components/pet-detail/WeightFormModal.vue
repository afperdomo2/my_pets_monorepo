<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconX } from '@tabler/icons-vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { useCreateWeight, useUpdateWeight } from '@/composables/useWeights'
import { toGrams } from '@/utils/formatters'
import type { WeightEntry } from '@/types/weight'

const props = defineProps<{
  petId: string
  entry?: WeightEntry | null
}>()

const emit = defineEmits<{
  close: []
}>()

const createWeight = useCreateWeight(computed(() => props.petId))
const updateWeight = useUpdateWeight(computed(() => props.petId))

const weightInput = ref<number | ''>('')
const unit = ref<'kg' | 'g'>('kg')
const measuredAt = ref<string | null>(new Date().toISOString().slice(0, 10))
const notes = ref('')
const error = ref('')

const isEdit = computed(() => !!props.entry)
const isPending = computed(() =>
  isEdit.value ? updateWeight.isPending.value : createWeight.isPending.value,
)

watch(
  () => props.entry,
  (entry) => {
    if (entry) {
      if (entry.weight_grams >= 1000) {
        unit.value = 'kg'
        weightInput.value = entry.weight_grams / 1000
      } else {
        unit.value = 'g'
        weightInput.value = entry.weight_grams
      }
      measuredAt.value = entry.measured_at.slice(0, 10)
      notes.value = entry.notes ?? ''
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  error.value = ''
  if (weightInput.value === '' || Number(weightInput.value) <= 0) {
    error.value = 'Ingresá un peso mayor a 0'
    return
  }
  if (!measuredAt.value) {
    error.value = 'Seleccioná la fecha de la medición'
    return
  }
  const grams = toGrams(Number(weightInput.value), unit.value)
  if (grams < 1 || grams > 500000) {
    error.value = 'El peso está fuera de rango'
    return
  }
  const payload = {
    weight_grams: grams,
    measured_at: measuredAt.value,
    notes: notes.value.trim() || undefined,
  }
  try {
    if (props.entry) {
      await updateWeight.mutateAsync({ id: props.entry.id, payload })
    } else {
      await createWeight.mutateAsync(payload)
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'No se pudo guardar la medición'
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal" v-focus-trap aria-modal="true" role="dialog" :aria-label="isEdit ? 'Editar medición de peso' : 'Registrar peso'">
        <div class="modal-header">
          <div>
            <h2 class="modal-title">{{ isEdit ? 'Editar medición' : 'Registrar peso' }}</h2>
            <p class="modal-subtitle">Guardá el peso para seguir su evolución</p>
          </div>
          <button type="button" class="modal-close" aria-label="Cerrar" @click="emit('close')">
            <IconX :size="18" :stroke-width="2.5" />
          </button>
        </div>
        <form class="modal-form" @submit.prevent="handleSubmit">
          <div class="field">
            <label class="field-label" for="weight-input">Peso</label>
            <div class="weight-row">
              <input
                id="weight-input"
                v-model.number="weightInput"
                class="field-input"
                type="number"
                min="0"
                step="any"
                placeholder="Ej. 12.5"
              />
              <div class="unit-toggle">
                <button
                  type="button"
                  class="unit-btn"
                  :class="{ 'unit-btn--active': unit === 'kg' }"
                  @click="unit = 'kg'"
                >kg</button>
                <button
                  type="button"
                  class="unit-btn"
                  :class="{ 'unit-btn--active': unit === 'g' }"
                  @click="unit = 'g'"
                >g</button>
              </div>
            </div>
          </div>
          <div class="field">
            <label class="field-label">Fecha de medición</label>
            <DatePicker v-model="measuredAt" :max-date="new Date()" />
          </div>
          <div class="field">
            <label class="field-label" for="weight-notes">Nota <span class="field-hint">(opcional)</span></label>
            <textarea
              id="weight-notes"
              v-model="notes"
              class="field-input"
              rows="2"
              maxlength="500"
              placeholder="Ej. Control veterinario"
            />
          </div>
          <p v-if="error" class="field-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancelar</button>
            <button type="submit" class="btn-primary" :disabled="isPending">
              {{ isEdit ? 'Guardar cambios' : 'Registrar peso' }}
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
  background: rgba(26, 26, 24, 0.5);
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
  max-width: 460px;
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
.weight-row {
  display: flex;
  gap: var(--space-2);
}
.weight-row .field-input {
  flex: 1;
}
.unit-toggle {
  display: flex;
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  overflow: hidden;
}
.unit-btn {
  border: none;
  background: var(--color-surface);
  padding: 0 var(--space-3);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-tertiary);
  cursor: pointer;
}
.unit-btn--active {
  background: var(--color-accent);
  color: var(--color-text-inverse);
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
</style>
