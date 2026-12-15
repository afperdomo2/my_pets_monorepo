<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconX } from '@tabler/icons-vue'
import {
  CARE_CATEGORIES,
  CARE_CATEGORY_LABELS,
  CARE_FREQUENCIES,
  CARE_FREQUENCY_LABELS,
  WEEKDAY_OPTIONS,
} from '@/constants/care'
import { useCreateCareTask, useUpdateCareTask } from '@/composables/useCare'
import type { CareCategory, CareFrequency, CareTask } from '@/types/care'

const props = defineProps<{
  petId: string
  task?: CareTask | null
}>()

const emit = defineEmits<{ close: [] }>()

const createMutation = useCreateCareTask()
const updateMutation = useUpdateCareTask()

const title = ref('')
const category = ref<CareCategory>('feeding')
const frequencyType = ref<CareFrequency>('daily')
const intervalValue = ref<number | ''>('')
const weekdays = ref<number[]>([])
const timesText = ref('')
const notes = ref('')
const active = ref(true)
const error = ref('')

const isEdit = computed(() => !!props.task)
const isPending = computed(() =>
  isEdit.value ? updateMutation.isPending.value : createMutation.isPending.value,
)

watch(
  () => props.task,
  (task) => {
    if (task) {
      title.value = task.title
      category.value = task.category
      frequencyType.value = task.frequency_type
      intervalValue.value = task.interval_value ?? ''
      weekdays.value = [...(task.weekdays ?? [])]
      timesText.value = (task.times ?? []).join(', ')
      notes.value = task.notes ?? ''
      active.value = task.active
    }
  },
  { immediate: true },
)

function toggleWeekday(day: number) {
  if (weekdays.value.includes(day)) {
    weekdays.value = weekdays.value.filter((d) => d !== day)
  } else {
    weekdays.value = [...weekdays.value, day]
  }
}

function parseTimes(raw: string): string[] | null {
  const parts = raw.split(/[,\s]+/).map((p) => p.trim()).filter(Boolean)
  const result: string[] = []
  for (const part of parts) {
    const match = /^(\d{1,2}):(\d{2})$/.exec(part)
    if (!match) return null
    const hour = Number(match[1])
    const minute = Number(match[2])
    if (hour > 23 || minute > 59) return null
    const normalized = `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
    if (!result.includes(normalized)) result.push(normalized)
  }
  return result
}

async function handleSubmit() {
  error.value = ''
  if (!title.value.trim()) {
    error.value = 'El nombre de la tarea es obligatorio'
    return
  }
  const times = parseTimes(timesText.value)
  if (!times || times.length === 0) {
    error.value = 'Ingresá horarios válidos con formato HH:MM separados por coma'
    return
  }
  if (frequencyType.value === 'every_days') {
    if (intervalValue.value === '' || Number(intervalValue.value) < 1) {
      error.value = 'Indicá cada cuántos días se repite'
      return
    }
  }
  if (frequencyType.value === 'weekly' && weekdays.value.length === 0) {
    error.value = 'Seleccioná al menos un día de la semana'
    return
  }
  const payload = {
    title: title.value.trim(),
    category: category.value,
    frequency_type: frequencyType.value,
    interval_value: frequencyType.value === 'every_days' ? Number(intervalValue.value) : null,
    weekdays: frequencyType.value === 'weekly' ? weekdays.value : [],
    times,
    notes: notes.value.trim() || undefined,
    active: active.value,
  }
  try {
    if (props.task) {
      await updateMutation.mutateAsync({ id: props.task.id, payload })
    } else {
      await createMutation.mutateAsync({ ...payload, pet_id: props.petId })
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'No se pudo guardar la tarea'
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal" v-focus-trap aria-modal="true" role="dialog" :aria-label="isEdit ? 'Editar tarea de rutina' : 'Nueva tarea de rutina'">
        <div class="modal-header">
          <div>
            <h2 class="modal-title">{{ isEdit ? 'Editar tarea' : 'Nueva tarea de rutina' }}</h2>
            <p class="modal-subtitle">Comida, paseo, higiene o entrenamiento</p>
          </div>
          <button type="button" class="modal-close" aria-label="Cerrar" @click="emit('close')">
            <IconX :size="18" :stroke-width="2.5" />
          </button>
        </div>
        <form class="modal-form" @submit.prevent="handleSubmit">
          <div class="form-row">
            <div class="field">
              <label class="field-label" for="care-title">Tarea</label>
              <input id="care-title" v-model="title" class="field-input" placeholder="Ej. Comida" maxlength="100" />
            </div>
            <div class="field">
              <label class="field-label" for="care-category">Categoría</label>
              <select id="care-category" v-model="category" class="field-input">
                <option v-for="c in CARE_CATEGORIES" :key="c" :value="c">
                  {{ CARE_CATEGORY_LABELS[c] }}
                </option>
              </select>
            </div>
          </div>

          <div class="field">
            <label class="field-label" for="care-freq">Frecuencia</label>
            <select id="care-freq" v-model="frequencyType" class="field-input">
              <option v-for="f in CARE_FREQUENCIES" :key="f" :value="f">
                {{ CARE_FREQUENCY_LABELS[f] }}
              </option>
            </select>
          </div>

          <div v-if="frequencyType === 'every_days'" class="field">
            <label class="field-label" for="care-interval">Cada cuántos días</label>
            <input id="care-interval" v-model.number="intervalValue" class="field-input" type="number" min="1" max="365" placeholder="Ej. 2" />
          </div>

          <div v-if="frequencyType === 'weekly'" class="field">
            <span class="field-label">Días de la semana</span>
            <div class="weekday-row">
              <button
                v-for="day in WEEKDAY_OPTIONS"
                :key="day.value"
                type="button"
                class="weekday-btn"
                :class="{ 'weekday-btn--active': weekdays.includes(day.value) }"
                :aria-pressed="weekdays.includes(day.value)"
                @click="toggleWeekday(day.value)"
              >
                {{ day.label }}
              </button>
            </div>
          </div>

          <div class="field">
            <label class="field-label" for="care-times">Horarios (HH:MM separados por coma)</label>
            <input id="care-times" v-model="timesText" class="field-input" placeholder="Ej. 08:00, 20:00" />
          </div>

          <div class="field">
            <label class="field-label" for="care-notes">Notas <span class="field-hint">(opcional)</span></label>
            <textarea id="care-notes" v-model="notes" class="field-input" rows="2" maxlength="1000" placeholder="Ej. 100 g de alimento" />
          </div>

          <label v-if="isEdit" class="checkbox-field">
            <input v-model="active" type="checkbox" />
            <span>Tarea activa</span>
          </label>

          <p v-if="error" class="field-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancelar</button>
            <button type="submit" class="btn-primary" :disabled="isPending">
              {{ isEdit ? 'Guardar cambios' : 'Crear tarea' }}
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
  max-width: 540px;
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
.weekday-row {
  display: flex;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.weekday-btn {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  border-radius: var(--radius-full);
  padding: var(--space-1) var(--space-3);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}
.weekday-btn--active {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-text-inverse);
}
.checkbox-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.checkbox-field input {
  width: 16px;
  height: 16px;
  accent-color: var(--color-accent);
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
