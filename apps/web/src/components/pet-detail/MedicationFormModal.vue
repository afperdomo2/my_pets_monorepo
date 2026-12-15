<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconX } from '@tabler/icons-vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import {
  MEDICATION_FREQUENCIES,
  MEDICATION_FREQUENCY_LABELS,
  MEDICATION_ROUTE_LABELS,
  MEDICATION_ROUTES,
} from '@/constants/medication'
import { useCreateMedication, useUpdateMedication, todayLocalDate } from '@/composables/useMedications'
import type { Medication, MedicationFrequency, MedicationRoute } from '@/types/medication'

const props = defineProps<{
  petId: string
  medication?: Medication | null
}>()

const emit = defineEmits<{ close: [] }>()

const createMutation = useCreateMedication()
const updateMutation = useUpdateMedication()

const name = ref('')
const dose = ref('')
const route = ref<MedicationRoute>('oral')
const frequencyType = ref<MedicationFrequency>('daily')
const intervalValue = ref<number | ''>('')
const timesText = ref('')
const startDate = ref<string | null>(todayLocalDate())
const endDate = ref<string | null>(null)
const reason = ref('')
const prescriber = ref('')
const instructions = ref('')
const error = ref('')

const isEdit = computed(() => !!props.medication)
const isPending = computed(() =>
  isEdit.value ? updateMutation.isPending.value : createMutation.isPending.value,
)

watch(
  () => props.medication,
  (med) => {
    if (med) {
      name.value = med.name
      dose.value = med.dose
      route.value = med.route
      frequencyType.value = med.frequency_type
      intervalValue.value = med.interval_value ?? ''
      timesText.value = (med.times ?? []).join(', ')
      startDate.value = med.start_date.slice(0, 10)
      endDate.value = med.end_date ? med.end_date.slice(0, 10) : null
      reason.value = med.reason ?? ''
      prescriber.value = med.prescriber ?? ''
      instructions.value = med.instructions ?? ''
    }
  },
  { immediate: true },
)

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
  if (!name.value.trim()) {
    error.value = 'El nombre del medicamento es obligatorio'
    return
  }
  if (!dose.value.trim()) {
    error.value = 'Indicá la dosis (ej. 1 tableta)'
    return
  }
  if (!startDate.value) {
    error.value = 'Seleccioná la fecha de inicio'
    return
  }
  if (endDate.value && endDate.value < startDate.value) {
    error.value = 'La fecha de fin no puede ser anterior a la de inicio'
    return
  }
  const requiresTimes = frequencyType.value === 'daily' || frequencyType.value === 'every_days'
  let times: string[] = []
  if (requiresTimes) {
    const parsed = parseTimes(timesText.value)
    if (!parsed || parsed.length === 0) {
      error.value = 'Ingresá horarios válidos con formato HH:MM separados por coma'
      return
    }
    times = parsed
  }
  if (frequencyType.value === 'every_days') {
    if (intervalValue.value === '' || Number(intervalValue.value) < 1) {
      error.value = 'Indicá cada cuántos días se administra'
      return
    }
  }

  const payload = {
    name: name.value.trim(),
    dose: dose.value.trim(),
    route: route.value,
    frequency_type: frequencyType.value,
    interval_value: frequencyType.value === 'every_days' ? Number(intervalValue.value) : null,
    times,
    start_date: startDate.value,
    end_date: endDate.value || null,
    reason: reason.value.trim() || undefined,
    prescriber: prescriber.value.trim() || undefined,
    instructions: instructions.value.trim() || undefined,
  }

  try {
    if (props.medication) {
      await updateMutation.mutateAsync({ id: props.medication.id, payload })
    } else {
      await createMutation.mutateAsync({ ...payload, pet_id: props.petId })
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'No se pudo guardar el medicamento'
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal" v-focus-trap aria-modal="true" role="dialog" :aria-label="isEdit ? 'Editar medicamento' : 'Nuevo medicamento'">
        <div class="modal-header">
          <div>
            <h2 class="modal-title">{{ isEdit ? 'Editar medicamento' : 'Nuevo medicamento' }}</h2>
            <p class="modal-subtitle">Definí la dosis y los horarios indicados por el veterinario</p>
          </div>
          <button type="button" class="modal-close" aria-label="Cerrar" @click="emit('close')">
            <IconX :size="18" :stroke-width="2.5" />
          </button>
        </div>
        <form class="modal-form" @submit.prevent="handleSubmit">
          <div class="form-row">
            <div class="field">
              <label class="field-label" for="med-name">Medicamento</label>
              <input id="med-name" v-model="name" class="field-input" placeholder="Ej. Amoxicilina" maxlength="100" />
            </div>
            <div class="field">
              <label class="field-label" for="med-dose">Dosis</label>
              <input id="med-dose" v-model="dose" class="field-input" placeholder="Ej. 1 tableta" maxlength="100" />
            </div>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="med-route">Vía</label>
              <select id="med-route" v-model="route" class="field-input">
                <option v-for="r in MEDICATION_ROUTES" :key="r" :value="r">
                  {{ MEDICATION_ROUTE_LABELS[r] }}
                </option>
              </select>
            </div>
            <div class="field">
              <label class="field-label" for="med-freq">Frecuencia</label>
              <select id="med-freq" v-model="frequencyType" class="field-input">
                <option v-for="f in MEDICATION_FREQUENCIES" :key="f" :value="f">
                  {{ MEDICATION_FREQUENCY_LABELS[f] }}
                </option>
              </select>
            </div>
          </div>

          <div v-if="frequencyType === 'every_days'" class="field">
            <label class="field-label" for="med-interval">Cada cuántos días</label>
            <input id="med-interval" v-model.number="intervalValue" class="field-input" type="number" min="1" max="365" placeholder="Ej. 3" />
          </div>

          <div v-if="frequencyType !== 'as_needed'" class="field">
            <label class="field-label" for="med-times">Horarios (HH:MM separados por coma)</label>
            <input id="med-times" v-model="timesText" class="field-input" placeholder="Ej. 08:00, 20:00" />
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label">Fecha de inicio</label>
              <DatePicker
                :model-value="startDate"
                placeholder="Seleccionar fecha"
                @update:model-value="startDate = $event"
              />
            </div>
            <div class="field">
              <label class="field-label">Fecha de fin <span class="field-hint">(opcional)</span></label>
              <DatePicker
                :model-value="endDate"
                placeholder="Sin fecha de fin"
                @update:model-value="endDate = $event"
              />
              <button v-if="endDate" type="button" class="link-btn" @click="endDate = null">
                Quitar fecha de fin
              </button>
            </div>
          </div>

          <div class="field">
            <label class="field-label" for="med-reason">Motivo <span class="field-hint">(opcional)</span></label>
            <input id="med-reason" v-model="reason" class="field-input" placeholder="Ej. Infección respiratoria" maxlength="1000" />
          </div>
          <div class="field">
            <label class="field-label" for="med-prescriber">Veterinario que lo indicó <span class="field-hint">(opcional)</span></label>
            <input id="med-prescriber" v-model="prescriber" class="field-input" placeholder="Nombre" maxlength="100" />
          </div>
          <div class="field">
            <label class="field-label" for="med-instructions">Indicaciones <span class="field-hint">(opcional)</span></label>
            <textarea id="med-instructions" v-model="instructions" class="field-input" rows="2" maxlength="1000" placeholder="Ej. Administrar con comida" />
          </div>

          <p v-if="error" class="field-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancelar</button>
            <button type="submit" class="btn-primary" :disabled="isPending">
              {{ isEdit ? 'Guardar cambios' : 'Crear medicamento' }}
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
  max-width: 560px;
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
.link-btn {
  align-self: flex-start;
  border: none;
  background: transparent;
  color: var(--color-accent);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
  padding: 0;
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
