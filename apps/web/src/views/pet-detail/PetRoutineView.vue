<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { IconPlus, IconCalendarEvent, IconEdit, IconTrash } from '@tabler/icons-vue'
import CareTaskFormModal from '@/components/pet-detail/CareTaskFormModal.vue'
import {
  useCareTasks,
  useCareLogs,
  useDeleteCareTask,
  useUpdateCareTask,
} from '@/composables/useCare'
import { describeCareSchedule, getCareCategoryLabel } from '@/constants/care'
import { formatDateOnly } from '@/utils/date'
import type { CareTask, CareTaskPayload } from '@/types/care'

const route = useRoute()
const petId = computed(() => String(route.params.id))

const { data: tasksData, isLoading, isError, refetch } = useCareTasks(petId)
const { data: logsData } = useCareLogs(petId)
const updateMutation = useUpdateCareTask()
const deleteMutation = useDeleteCareTask()

const tasks = computed<CareTask[]>(() => tasksData.value ?? [])
const logs = computed(() => (logsData.value ?? []).slice(0, 10))

const showForm = ref(false)
const editing = ref<CareTask | null>(null)
const toDelete = ref<CareTask | null>(null)

function openCreate() {
  editing.value = null
  showForm.value = true
}

function openEdit(task: CareTask) {
  editing.value = task
  showForm.value = true
}

function toPayload(task: CareTask, active: boolean): CareTaskPayload {
  return {
    title: task.title,
    category: task.category,
    frequency_type: task.frequency_type,
    interval_value: task.interval_value,
    weekdays: task.weekdays,
    times: task.times,
    notes: task.notes ?? undefined,
    active,
  }
}

async function toggleActive(task: CareTask) {
  await updateMutation.mutateAsync({ id: task.id, payload: toPayload(task, !task.active) })
}

async function confirmDelete() {
  if (!toDelete.value) return
  await deleteMutation.mutateAsync(toDelete.value.id)
  toDelete.value = null
}
</script>

<template>
  <div class="routine-view">
    <header class="routine-header">
      <div>
        <h2 class="routine-title">
          <IconCalendarEvent :size="20" :stroke-width="1.75" />
          Rutina diaria
        </h2>
        <p class="routine-subtitle">Tareas recurrentes de cuidado</p>
      </div>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Nueva tarea
      </button>
    </header>

    <div v-if="isLoading" class="state-box" role="status">Cargando rutina…</div>
    <div v-else-if="isError" class="state-box state-box--error" role="alert">
      <p>No se pudo cargar la rutina.</p>
      <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
    </div>

    <div v-else-if="tasks.length === 0" class="state-box state-box--empty">
      <p class="empty-title">Sin tareas de rutina</p>
      <p class="empty-text">Agregá comidas, paseos, cepillados o entrenamiento con su horario.</p>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Crear primera tarea
      </button>
    </div>

    <template v-else>
      <ul class="task-list">
        <li v-for="task in tasks" :key="task.id" class="task-card" :class="{ 'task-card--inactive': !task.active }">
          <div class="task-main">
            <div class="task-title-row">
              <h3 class="task-title">{{ task.title }}</h3>
              <span class="task-cat">{{ getCareCategoryLabel(task.category) }}</span>
              <span v-if="!task.active" class="task-inactive">Inactiva</span>
            </div>
            <p class="task-schedule">{{ describeCareSchedule(task) }}</p>
            <p v-if="task.notes" class="task-notes">{{ task.notes }}</p>
          </div>
          <div class="task-actions">
            <button
              type="button"
              class="btn-link"
              :disabled="updateMutation.isPending.value"
              @click="toggleActive(task)"
            >
              {{ task.active ? 'Pausar' : 'Activar' }}
            </button>
            <button type="button" class="btn-link" @click="openEdit(task)">
              <IconEdit :size="14" /> Editar
            </button>
            <button type="button" class="btn-link btn-link--danger" @click="toDelete = task">
              <IconTrash :size="14" /> Eliminar
            </button>
          </div>
        </li>
      </ul>

      <section v-if="logs.length > 0" class="logs-section">
        <h3 class="section-title">Últimos registros</h3>
        <ul class="logs-list">
          <li v-for="log in logs" :key="log.id" class="log-row">
            <span>{{ formatDateOnly(log.scheduled_date) }} · {{ log.scheduled_time }}</span>
            <span class="log-status" :class="`log-status--${log.status}`">
              {{ log.status === 'done' ? 'Hecho' : 'Omitido' }}
            </span>
            <span class="log-task">{{ tasks.find((t) => t.id === log.task_id)?.title ?? 'Tarea' }}</span>
          </li>
        </ul>
      </section>
    </template>

    <CareTaskFormModal
      v-if="showForm"
      :pet-id="petId"
      :task="editing"
      @close="showForm = false; editing = null"
    />

    <Teleport to="body">
      <div v-if="toDelete" class="modal-backdrop" @click.self="toDelete = null">
        <div class="confirm-modal" v-focus-trap aria-modal="true" role="dialog" aria-label="Eliminar tarea">
          <h3>¿Eliminar {{ toDelete.title }}?</h3>
          <p>Se eliminará la tarea y su historial de cumplimiento.</p>
          <div class="confirm-actions">
            <button type="button" class="btn-secondary" @click="toDelete = null">Cancelar</button>
            <button
              type="button"
              class="btn-danger"
              :disabled="deleteMutation.isPending.value"
              @click="confirmDelete"
            >
              Eliminar
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.routine-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.routine-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}
.routine-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.routine-subtitle {
  margin: var(--space-1) 0 0;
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
.state-box {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
}
.state-box--error {
  color: var(--color-error);
}
.empty-title {
  margin: 0;
  font-weight: 600;
  color: var(--color-text-primary);
}
.empty-text {
  margin: 0;
  max-width: 360px;
}
.task-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.task-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  background: var(--color-surface);
}
.task-card--inactive {
  opacity: 0.7;
  background: var(--color-bg-alt);
}
.task-title-row {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.task-title {
  margin: 0;
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.task-cat {
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}
.task-inactive {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
}
.task-schedule {
  margin: var(--space-1) 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}
.task-notes {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.task-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3);
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-2);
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
.section-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-xs);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-tertiary);
}
.logs-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.log-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}
.log-status {
  padding: 1px 6px;
  border-radius: var(--radius-full);
  font-weight: 600;
}
.log-status--done {
  background: #dcfce7;
  color: #166534;
}
.log-status--skipped {
  background: #fef9c3;
  color: #854d0e;
}
.log-task {
  color: var(--color-text-tertiary);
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
  background: rgba(26, 26, 24, 0.5);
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
  line-height: 1.5;
}
.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}
</style>
