<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCalendarEvent, IconCheck, IconX } from '@tabler/icons-vue'
import DashboardPanel from '@/components/dashboard/DashboardPanel.vue'
import ActionButton from '@/components/ui/ActionButton.vue'
import StatusPill from '@/components/ui/StatusPill.vue'
import {
  useTodayCare,
  useCreateCareLog,
  useDeleteCareLog,
} from '@/composables/useCare'
import { todayLocalDate } from '@/composables/useMedications'
import { getCareCategoryLabel } from '@/constants/care'
import type { TodayTask } from '@/types/care'

type PillTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

const today = ref(todayLocalDate())
const { data, isLoading, isError, isFetching, refetch } = useTodayCare(today)
const createLog = useCreateCareLog()
const deleteLog = useDeleteCareLog()

const busyKey = ref<string | null>(null)
const actionError = ref('')

const tasks = computed<TodayTask[]>(() => {
  const list = data.value?.tasks ?? []
  return [...list].sort((a, b) => {
    if (a.scheduled_time !== b.scheduled_time) {
      return a.scheduled_time.localeCompare(b.scheduled_time)
    }
    return a.pet_name.localeCompare(b.pet_name)
  })
})

const statusMeta: Record<string, { label: string; tone: PillTone }> = {
  pending: { label: 'Pendiente', tone: 'neutral' },
  done: { label: 'Hecho', tone: 'success' },
  skipped: { label: 'Omitido', tone: 'warning' },
  missed: { label: 'Vencido', tone: 'danger' },
}

function pillFor(status: string) {
  return statusMeta[status] ?? { label: status, tone: 'neutral' as PillTone }
}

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
</script>

<template>
  <DashboardPanel
    title="Rutina de hoy"
    :icon="IconCalendarEvent"
    refreshable
    :is-fetching="isFetching"
    @refresh="refetch()"
  >
    <p v-if="actionError" class="dash-error" role="alert">{{ actionError }}</p>

    <div v-if="isLoading" class="dash-state">Cargando rutina…</div>
    <div v-else-if="isError" class="dash-state dash-state--error">
      No se pudo cargar la rutina de hoy.
    </div>
    <div v-else-if="tasks.length === 0" class="dash-state">
      No hay tareas de rutina para hoy.
    </div>

    <ul v-else class="item-list">
      <li
        v-for="task in tasks"
        :key="`${task.task_id}-${task.scheduled_time}`"
        class="item-row"
        :class="{ 'item-row--done': task.status === 'done' }"
      >
        <div class="item-info">
          <span class="item-time">{{ task.scheduled_time }}</span>
          <div class="item-text">
            <p class="item-name">{{ task.title }} · {{ task.pet_name }}</p>
            <div class="item-meta">
              <span class="item-detail">{{ getCareCategoryLabel(task.category) }}</span>
              <StatusPill :label="pillFor(task.status).label" :tone="pillFor(task.status).tone" />
            </div>
          </div>
        </div>
        <div class="item-actions">
          <template v-if="task.status === 'pending' || task.status === 'missed'">
            <ActionButton
              variant="subtle"
              size="sm"
              :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
              @click="markTask(task, 'done')"
            >
              <IconCheck :size="14" :stroke-width="2" aria-hidden="true" />
              Hecho
            </ActionButton>
            <ActionButton
              variant="ghost"
              size="sm"
              :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
              @click="markTask(task, 'skipped')"
            >
              <IconX :size="14" :stroke-width="2" aria-hidden="true" />
              Omitir
            </ActionButton>
          </template>
          <ActionButton
            v-else
            variant="ghost"
            size="sm"
            :disabled="busyKey === `${task.task_id}-${task.scheduled_time}`"
            @click="undoTask(task)"
          >
            Deshacer
          </ActionButton>
        </div>
      </li>
    </ul>
  </DashboardPanel>
</template>

<style scoped>
.dash-state {
  margin: 0;
  padding: var(--space-2) 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.dash-state--error,
.dash-error {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-danger);
}

.item-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--color-border-light);
}

.item-row:first-child {
  padding-top: 0;
}

.item-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.item-info {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
}

.item-time {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 52px;
  padding: 2px var(--space-2);
  border-radius: var(--radius-md);
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
  font-size: var(--text-xs);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.item-text {
  min-width: 0;
}

.item-name {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}

.item-row--done .item-name {
  color: var(--color-text-secondary);
}

.item-meta {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
  margin-top: 2px;
}

.item-detail {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.item-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-1);
  flex-shrink: 0;
}

@media (max-width: 600px) {
  .item-row {
    flex-wrap: wrap;
    align-items: flex-start;
  }

  .item-actions {
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
