<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconPlus, IconCalendarEvent, IconEdit, IconTrash } from '@tabler/icons-vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import AppointmentFormModal from '@/components/appointments/AppointmentFormModal.vue'
import { useGetPets } from '@/composables/usePets'
import {
  useAppointments,
  useDeleteAppointment,
  useUpdateAppointmentStatus,
} from '@/composables/useAppointments'
import {
  formatAppointmentDateTime,
  getAppointmentStatusLabel,
} from '@/constants/appointment'
import { PER_PAGE_DEFAULT } from '@/constants/pagination'
import type { Appointment } from '@/types/appointment'

const scope = ref('upcoming')
const page = ref(1)
const perPage = ref(PER_PAGE_DEFAULT)

const { data: petsData } = useGetPets()
const pets = computed(() => petsData.value ?? [])
const petNames = computed(() => {
  const map = new Map<string, string>()
  for (const pet of pets.value) map.set(pet.id, pet.name)
  return map
})

const { data: listData, isLoading, isError, refetch } = useAppointments({ scope, page, perPage })
const appointments = computed<Appointment[]>(() => listData.value?.data ?? [])
const total = computed(() => listData.value?.total ?? 0)
const totalPages = computed(() => listData.value?.total_pages ?? 0)

const statusMutation = useUpdateAppointmentStatus()
const deleteMutation = useDeleteAppointment()

const showForm = ref(false)
const editing = ref<Appointment | null>(null)
const toDelete = ref<Appointment | null>(null)

function switchScope(value: string) {
  scope.value = value
  page.value = 1
}

function openCreate() {
  editing.value = null
  showForm.value = true
}

function openEdit(appointment: Appointment) {
  editing.value = appointment
  showForm.value = true
}

async function changeStatus(appointment: Appointment, status: string) {
  await statusMutation.mutateAsync({ id: appointment.id, status })
}

async function confirmDelete() {
  if (!toDelete.value) return
  await deleteMutation.mutateAsync(toDelete.value.id)
  toDelete.value = null
}
</script>

<template>
  <div class="appointments-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">
          <IconCalendarEvent :size="22" :stroke-width="1.75" />
          Citas veterinarias
        </h1>
        <p class="page-subtitle">Agenda de visitas, controles y vacunación</p>
      </div>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Nueva cita
      </button>
    </header>

    <div class="scope-tabs" role="tablist" aria-label="Filtrar citas">
      <button
        type="button"
        class="scope-btn"
        :class="{ 'scope-btn--active': scope === 'upcoming' }"
        role="tab"
        :aria-selected="scope === 'upcoming'"
        @click="switchScope('upcoming')"
      >
        Próximas
      </button>
      <button
        type="button"
        class="scope-btn"
        :class="{ 'scope-btn--active': scope === 'past' }"
        role="tab"
        :aria-selected="scope === 'past'"
        @click="switchScope('past')"
      >
        Pasadas y cerradas
      </button>
    </div>

    <div v-if="isLoading" class="state-card">Cargando citas…</div>
    <div v-else-if="isError" class="state-card state-card--error">
      No se pudieron cargar las citas.
      <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
    </div>
    <div v-else-if="appointments.length === 0" class="state-card">
      {{ scope === 'upcoming' ? 'No hay próximas citas agendadas.' : 'No hay citas pasadas ni cerradas.' }}
    </div>

    <template v-else>
      <div class="appt-grid">
        <article
          v-for="appointment in appointments"
          :key="appointment.id"
          class="appt-card"
          :class="`appt-card--${appointment.status}`"
        >
          <div class="appt-head">
            <div>
              <h2 class="appt-title">{{ appointment.title }}</h2>
              <p class="appt-pet">{{ petNames.get(appointment.pet_id) ?? 'Mascota' }}</p>
            </div>
            <span class="status-badge" :class="`status-badge--${appointment.status}`">
              {{ getAppointmentStatusLabel(appointment.status) }}
            </span>
          </div>

          <p class="appt-when">{{ formatAppointmentDateTime(appointment.starts_at) }}</p>

          <div class="appt-meta">
            <span v-if="appointment.vet_name">Vet: {{ appointment.vet_name }}</span>
            <span v-if="appointment.clinic">{{ appointment.clinic }}</span>
            <span v-if="appointment.address">{{ appointment.address }}</span>
            <span v-if="appointment.phone">Tel: {{ appointment.phone }}</span>
            <span v-if="appointment.duration_minutes">Duración: {{ appointment.duration_minutes }} min</span>
          </div>

          <p v-if="appointment.reason" class="appt-notes"><strong>Notas previas:</strong> {{ appointment.reason }}</p>
          <p v-if="appointment.notes" class="appt-notes"><strong>Notas:</strong> {{ appointment.notes }}</p>

          <div class="appt-actions">
            <button type="button" class="btn-link" @click="openEdit(appointment)">
              <IconEdit :size="14" /> Editar
            </button>
            <button
              v-if="appointment.status === 'scheduled'"
              type="button"
              class="btn-link"
              :disabled="statusMutation.isPending.value"
              @click="changeStatus(appointment, 'completed')"
            >
              Completar
            </button>
            <button
              v-if="appointment.status === 'scheduled'"
              type="button"
              class="btn-link"
              :disabled="statusMutation.isPending.value"
              @click="changeStatus(appointment, 'cancelled')"
            >
              Cancelar cita
            </button>
            <button
              v-if="appointment.status === 'cancelled'"
              type="button"
              class="btn-link"
              :disabled="statusMutation.isPending.value"
              @click="changeStatus(appointment, 'scheduled')"
            >
              Reactivar
            </button>
            <button type="button" class="btn-link btn-link--danger" @click="toDelete = appointment">
              <IconTrash :size="14" /> Eliminar
            </button>
          </div>
        </article>
      </div>

      <footer v-if="totalPages > 1" class="list-footer">
        <AppPagination
          :current-page="page"
          :total-pages="totalPages"
          :total-items="total"
          :per-page="perPage"
          @update:page="page = $event"
        />
      </footer>
    </template>

    <AppointmentFormModal
      v-if="showForm"
      :appointment="editing"
      @close="showForm = false; editing = null"
    />

    <Teleport to="body">
      <div v-if="toDelete" class="modal-backdrop" @click.self="toDelete = null">
        <div class="confirm-modal" v-focus-trap aria-modal="true" role="dialog" aria-label="Eliminar cita">
          <h3>¿Eliminar la cita "{{ toDelete.title }}"?</h3>
          <p>Esta acción no se puede deshacer.</p>
          <div class="confirm-actions">
            <button type="button" class="btn-secondary" @click="toDelete = null">Cancelar</button>
            <button type="button" class="btn-danger" :disabled="deleteMutation.isPending.value" @click="confirmDelete">
              Eliminar
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.appointments-view {
  width: 100%;
  padding: var(--space-8) var(--space-10);
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
}
.page-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 700;
  color: var(--color-text-primary);
}
.page-subtitle {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.btn-add {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  padding: var(--space-2) var(--space-4);
  cursor: pointer;
}
.scope-tabs {
  display: inline-flex;
  gap: var(--space-1);
  padding: var(--space-1);
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  align-self: flex-start;
  max-width: 100%;
  overflow-x: auto;
}
.scope-btn {
  border: none;
  background: transparent;
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-tertiary);
  cursor: pointer;
  white-space: nowrap;
}
.scope-btn--active {
  background: var(--color-surface);
  color: var(--color-accent-dark);
  box-shadow: var(--shadow-sm);
}
.state-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-10) var(--space-5);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
}
.state-card--error {
  color: var(--color-error);
}
.appt-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: var(--space-4);
}
.appt-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.appt-card--cancelled {
  opacity: 0.75;
  background: var(--color-bg-alt);
}
.appt-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
}
.appt-title {
  margin: 0;
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.appt-pet {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.status-badge {
  flex-shrink: 0;
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  background: var(--color-species-fish-bg);
  color: var(--color-species-fish-text);
}
.status-badge--completed {
  background: #dcfce7;
  color: #166534;
}
.status-badge--cancelled {
  background: #fee2e2;
  color: #991b1b;
}
.appt-when {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.appt-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1) var(--space-3);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.appt-notes {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.45;
  overflow-wrap: anywhere;
}
.appt-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-2);
  margin-top: var(--space-1);
}
.btn-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  padding: 0;
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.btn-link:hover:not(:disabled) {
  color: var(--color-accent);
}
.btn-link:disabled {
  opacity: 0.5;
}
.btn-link--danger:hover {
  color: var(--color-error);
}
.list-footer {
  display: flex;
  justify-content: center;
}
.btn-secondary,
.btn-danger {
  border-radius: var(--radius-md);
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-secondary {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-danger {
  border: none;
  background: var(--color-error);
  color: #fff;
}
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: var(--color-overlay);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}
.confirm-modal {
  background: var(--color-surface);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  padding: var(--space-6);
  max-width: 400px;
  width: 100%;
}
.confirm-modal h3 {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--text-lg);
}
.confirm-modal p {
  margin: 0 0 var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}
.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}
@media (max-width: 768px) {
  .appointments-view {
    padding: var(--space-5) var(--space-4);
    gap: var(--space-4);
  }
  .appt-grid {
    grid-template-columns: 1fr;
  }
}
</style>
