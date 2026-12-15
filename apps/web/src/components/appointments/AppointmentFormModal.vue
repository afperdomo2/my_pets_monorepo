<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { IconX } from '@tabler/icons-vue'
import { useGetPets } from '@/composables/usePets'
import {
  useCreateAppointment,
  useUpdateAppointment,
} from '@/composables/useAppointments'
import {
  APPOINTMENT_STATUSES,
  APPOINTMENT_STATUS_LABELS,
  isoToLocalInput,
  localInputToIso,
} from '@/constants/appointment'
import type { Appointment, AppointmentStatus } from '@/types/appointment'
import { appointmentSchema } from '@/schemas/appointment'

const props = defineProps<{
  appointment?: Appointment | null
}>()

const emit = defineEmits<{ close: [] }>()

const createMutation = useCreateAppointment()
const updateMutation = useUpdateAppointment()
const { data: petsData } = useGetPets()
const pets = computed(() => petsData.value ?? [])

const petId = ref('')
const title = ref('')
const startsAt = ref('')
const duration = ref<number | ''>('')
const vetName = ref('')
const clinic = ref('')
const address = ref('')
const phone = ref('')
const reason = ref('')
const notes = ref('')
const status = ref<AppointmentStatus>('scheduled')
const error = ref('')
const fieldErrors = ref<Record<string, string>>({})

const isEdit = computed(() => !!props.appointment)
const isPending = computed(() =>
  isEdit.value ? updateMutation.isPending.value : createMutation.isPending.value,
)

watch(
  () => props.appointment,
  (appointment) => {
    if (appointment) {
      petId.value = appointment.pet_id
      title.value = appointment.title
      startsAt.value = isoToLocalInput(appointment.starts_at)
      duration.value = appointment.duration_minutes ?? ''
      vetName.value = appointment.vet_name ?? ''
      clinic.value = appointment.clinic ?? ''
      address.value = appointment.address ?? ''
      phone.value = appointment.phone ?? ''
      reason.value = appointment.reason ?? ''
      notes.value = appointment.notes ?? ''
      status.value = appointment.status
    }
  },
  { immediate: true },
)

async function handleSubmit() {
  error.value = ''
  if (!petId.value) {
    error.value = 'Seleccioná una mascota'
    return
  }
  if (!title.value.trim()) {
    error.value = 'Indicá el motivo o título de la cita'
    return
  }
  if (!startsAt.value) {
    error.value = 'Seleccioná fecha y hora'
    return
  }
  const payload = {
    pet_id: petId.value,
    title: title.value.trim(),
    starts_at: localInputToIso(startsAt.value),
    duration_minutes: duration.value === '' ? null : Number(duration.value),
    vet_name: vetName.value.trim() || undefined,
    clinic: clinic.value.trim() || undefined,
    address: address.value.trim() || undefined,
    phone: phone.value.trim() || undefined,
    reason: reason.value.trim() || undefined,
    notes: notes.value.trim() || undefined,
    status: status.value,
  }
  fieldErrors.value = {}
  const parsed = appointmentSchema.safeParse(payload)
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
    if (props.appointment) {
      await updateMutation.mutateAsync({ id: props.appointment.id, payload: parsed.data })
    } else {
      await createMutation.mutateAsync(parsed.data)
    }
    emit('close')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'No se pudo guardar la cita'
  }
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal" v-focus-trap aria-modal="true" role="dialog" :aria-label="isEdit ? 'Editar cita' : 'Nueva cita'">
        <div class="modal-header">
          <div>
            <h2 class="modal-title">{{ isEdit ? 'Editar cita' : 'Nueva cita veterinaria' }}</h2>
            <p class="modal-subtitle">Agendá visitas, controles y vacunación</p>
          </div>
          <button type="button" class="modal-close" aria-label="Cerrar" @click="emit('close')">
            <IconX :size="18" :stroke-width="2.5" />
          </button>
        </div>
        <form class="modal-form" @submit.prevent="handleSubmit">
          <div class="form-row">
            <div class="field">
              <label class="field-label" for="appt-pet">Mascota</label>
              <select id="appt-pet" v-model="petId" class="field-input">
                <option value="" disabled>Seleccionar…</option>
                <option v-for="pet in pets" :key="pet.id" :value="pet.id">{{ pet.name }}</option>
              </select>
              <p v-if="fieldErrors.pet_id" class="field-error">{{ fieldErrors.pet_id }}</p>
            </div>
            <div class="field">
              <label class="field-label" for="appt-title">Motivo / título</label>
              <input id="appt-title" v-model="title" class="field-input" :aria-invalid="!!fieldErrors.title" placeholder="Ej. Control anual" maxlength="150" />
              <p v-if="fieldErrors.title" class="field-error">{{ fieldErrors.title }}</p>
            </div>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="appt-when">Fecha y hora</label>
              <input id="appt-when" v-model="startsAt" class="field-input" :aria-invalid="!!fieldErrors.starts_at" type="datetime-local" />
              <p v-if="fieldErrors.starts_at" class="field-error">{{ fieldErrors.starts_at }}</p>
            </div>
            <div class="field">
              <label class="field-label" for="appt-duration">Duración (min) <span class="field-hint">(opcional)</span></label>
              <input id="appt-duration" v-model.number="duration" class="field-input" type="number" min="5" max="1440" placeholder="30" />
            </div>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="appt-vet">Veterinario <span class="field-hint">(opcional)</span></label>
              <input id="appt-vet" v-model="vetName" class="field-input" maxlength="100" />
            </div>
            <div class="field">
              <label class="field-label" for="appt-clinic">Clínica <span class="field-hint">(opcional)</span></label>
              <input id="appt-clinic" v-model="clinic" class="field-input" maxlength="150" />
            </div>
          </div>

          <div class="form-row">
            <div class="field">
              <label class="field-label" for="appt-address">Dirección <span class="field-hint">(opcional)</span></label>
              <input id="appt-address" v-model="address" class="field-input" maxlength="200" />
            </div>
            <div class="field">
              <label class="field-label" for="appt-phone">Teléfono <span class="field-hint">(opcional)</span></label>
              <input id="appt-phone" v-model="phone" class="field-input" type="tel" maxlength="30" />
            </div>
          </div>

          <div class="field">
            <label class="field-label" for="appt-reason">Notas previas <span class="field-hint">(opcional)</span></label>
            <textarea id="appt-reason" v-model="reason" class="field-input" rows="2" maxlength="1000" placeholder="Ej. Llevar carnet de vacunas" />
          </div>
          <div class="field">
            <label class="field-label" for="appt-notes">Notas posteriores <span class="field-hint">(opcional)</span></label>
            <textarea id="appt-notes" v-model="notes" class="field-input" rows="2" maxlength="1000" />
          </div>

          <div v-if="isEdit" class="field">
            <label class="field-label" for="appt-status">Estado</label>
            <select id="appt-status" v-model="status" class="field-input">
              <option v-for="s in APPOINTMENT_STATUSES" :key="s" :value="s">
                {{ APPOINTMENT_STATUS_LABELS[s] }}
              </option>
            </select>
          </div>

          <p v-if="error" class="field-error" role="alert">{{ error }}</p>
          <div class="modal-actions">
            <button type="button" class="btn-secondary" @click="emit('close')">Cancelar</button>
            <button type="submit" class="btn-primary" :disabled="isPending">
              {{ isEdit ? 'Guardar cambios' : 'Agendar cita' }}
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
  max-width: 580px;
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
