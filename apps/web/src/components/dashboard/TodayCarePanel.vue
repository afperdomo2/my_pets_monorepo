<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCalendarEvent, IconRefresh } from '@tabler/icons-vue'
import {
  useTodayCare,
  useCreateCareLog,
  useDeleteCareLog,
} from '@/composables/useCare'
import { todayLocalDate } from '@/composables/useMedications'
import { getCareCategoryLabel } from '@/constants/care'
import type { TodayTask } from '@/types/care'

const today = ref(todayLocalDate())
const { data, isLoading, isError, isFetching, refetch } = useTodayCare(today)
const createLog = useCreateCareLog()
const deleteLog = useDeleteCareLog()

const busyKey = ref<string | null>(null)
const actionError = ref('')

const tasks = computed<TodayTask[]>(() => {
  const list = data.value?.tasks ?? []
  return [...list].sort((a, b) => {
    if (a.pet_name !== b.pet_name) return a.pet_name.localeCompare(b.pet_name)
    return a.scheduled_time.localeCompare(b.scheduled_time)
  })
})

async function markTask(task: TodayTask, status: 'done' | 'skipped') {
  actionError.value = ''
  busyKey.value = `${task.task_id}-${task.scheduled_time}`
  try {
    await createLog.mutateAsync({
      task_id: task.task_id,
      scheduled_date: today.value,
      scheduled_time: task.scheduled_time,
      status,
    })
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'No se pudo registrar la tarea'
  } finally {
    busyKey.value = null
  }
}

async function undoTask(task: TodayTask) {
  if (!task.log_id) return
  actionError.value = ''
  busyKey.value = `${task.task_id}-${task.scheduled_time}`
  try {
    await deleteLog.mutateAsync(task.log_id)
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'No se pudo deshacer el registro'
  } finally {
    busyKey.value = null
  }
}

const statusLabels: Record<string, string> = {
  pending: 'Pendiente',
  done: 'Hecho',
  skipped: 'Omitido',
  missed: 'Vencido',
}
</script>

<template>
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconCalendarEvent :size="18" :stroke-width="1.75" />
        Rutina de hoy
      </h2>
      <button type="button" class="btn-refresh" :disabled="isFetching" aria-label="Actualizar" @click="refetch()">
        <IconRefresh :size="16" :class="{ spinning: isFetching }" />
      </button>
    </div>

    <p v-if="actionError" class="panel-error" role="alert">{{ actionError }}</p>

    <div v-if="isLoading" class="panel-state">Cargando rutina…</div>
    <div v-else-if="isError" class="panel-state panel-state--error">
      No se pudo cargar la rutina de hoy.
    </div>
    <div v-else-if="tasks.length === 0" class="panel-state">
      No hay tareas de rutina para hoy.
    </div>

    <ul v-else class="task-list">
      <li v-for="task in tasks" :key="`${task.task_id}-${task.scheduled_time}`" class="task-row">
        <div class="task-info">
          <span class="task-time">{{ task.scheduled_time }}</span>
          <div>
            <p class="task-name">{{ task.title }} · {{ task.pet_name }}</p>
            <p class="task-detail">{{ getCareCategoryLabel(task.category) }}</p>
          </div>
        </div>
        <div class="task-actions">
          <span class="task-status" :class="`task-status--${task.status}`">
            {{ statusLabels[task.status] ?? task.status }}
          </span>
          <template v-if="task.status === 'pending' || task.status === 'missed'">
            <button
              type="button"
              class="btn-done"
              :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
              @click="markTask(task, 'done')"
            >
              Hecho
            </button>
            <button
              type="button"
              class="btn-skip"
              :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
              @click="markTask(task, 'skipped')"
            >
              Omitir
            </button>
          </template>
          <button
            v-else
            type="button"
            class="btn-undo"
            :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
            @click="undoTask(task)"
          >
            Deshacer
          </button>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.panel {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  box-shadow: var(--shadow-sm);
}
.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
}
.panel-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.btn-refresh {
  border: 1px solid var(--color-border-light);
  background: var(--color-surface);
  color: var(--color-text-tertiary);
  border-radius: var(--radius-md);
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
.spinning {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.panel-state {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  padding: var(--space-4) 0;
}
.panel-state--error,
.panel-error {
  color: var(--color-error);
  font-size: var(--text-sm);
  margin: 0;
}
.task-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.task-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
  padding-bottom: var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
}
.task-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.task-info {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
}
.task-time {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--color-text-secondary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-md);
  padding: var(--space-1) var(--space-2);
  min-width: 52px;
  text-align: center;
}
.task-name {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.task-detail {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.task-actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.task-status {
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}
.task-status--done {
  background: #dcfce7;
  color: #166534;
}
.task-status--skipped {
  background: #fef9c3;
  color: #854d0e;
}
.task-status--missed {
  background: #fee2e2;
  color: #991b1b;
}
.task-status--pending {
  background: #dbeafe;
  color: #1e40af;
}
.btn-done,
.btn-skip,
.btn-undo {
  border-radius: var(--radius-md);
  font-size: var(--text-xs);
  font-weight: 600;
  padding: var(--space-1) var(--space-3);
  cursor: pointer;
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
}
.btn-done {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-text-inverse);
}
.btn-done:disabled,
.btn-skip:disabled,
.btn-undo:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>
