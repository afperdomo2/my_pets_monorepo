<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconCheck, IconPill, IconPlus, IconX } from '@tabler/icons-vue'
import DashboardPanel from '@/components/dashboard/DashboardPanel.vue'
import ActionButton from '@/components/ui/ActionButton.vue'
import StatusPill from '@/components/ui/StatusPill.vue'
import {
  useTodayMedications,
  useCreateMedicationLog,
  useDeleteMedicationLog,
  todayLocalDate,
} from '@/composables/useMedications'
import type { TodayDose } from '@/types/medication'

type PillTone = 'neutral' | 'success' | 'warning' | 'danger' | 'info'

const today = ref(todayLocalDate())
const { data, isLoading, isError, isFetching, refetch } = useTodayMedications(today)
const createLog = useCreateMedicationLog()
const deleteLog = useDeleteMedicationLog()

const busyKey = ref<string | null>(null)
const actionError = ref('')

const doses = computed<TodayDose[]>(() => {
  const list = data.value?.doses ?? []
  return [...list].sort((a, b) => {
    if (a.scheduled_time !== b.scheduled_time) {
      return a.scheduled_time.localeCompare(b.scheduled_time)
    }
    return a.pet_name.localeCompare(b.pet_name)
  })
})
const asNeeded = computed(() => data.value?.as_needed ?? [])

const statusMeta: Record<string, { label: string; tone: PillTone }> = {
  pending: { label: 'Pendiente', tone: 'neutral' },
  given: { label: 'Administrado', tone: 'success' },
  skipped: { label: 'Omitido', tone: 'warning' },
  missed: { label: 'Vencido', tone: 'danger' },
}

function pillFor(status: string) {
  return statusMeta[status] ?? { label: status, tone: 'neutral' as PillTone }
}

function currentTime(): string {
  const now = new Date()
  return `${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}`
}

async function markDose(dose: TodayDose, status: 'given' | 'skipped') {
  actionError.value = ''
  busyKey.value = `${dose.medication_id}-${dose.scheduled_time}`
  try {
    await createLog.mutateAsync({
      medicationId: dose.medication_id,
      payload: {
        scheduled_date: today.value,
        scheduled_time: dose.scheduled_time,
        status,
      },
    })
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'No se pudo registrar la toma'
  } finally {
    busyKey.value = null
  }
}

async function undoDose(dose: TodayDose) {
  if (!dose.log_id) return
  actionError.value = ''
  busyKey.value = `${dose.medication_id}-${dose.scheduled_time}`
  try {
    await deleteLog.mutateAsync(dose.log_id)
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'No se pudo deshacer el registro'
  } finally {
    busyKey.value = null
  }
}

async function logAsNeeded(medicationId: string) {
  actionError.value = ''
  busyKey.value = medicationId
  try {
    await createLog.mutateAsync({
      medicationId,
      payload: {
        scheduled_date: today.value,
        scheduled_time: currentTime(),
        status: 'given',
      },
    })
  } catch (e) {
    actionError.value = e instanceof Error ? e.message : 'No se pudo registrar la toma'
  } finally {
    busyKey.value = null
  }
}
</script>

<template>
  <DashboardPanel
    title="Tomas de hoy"
    :icon="IconPill"
    refreshable
    :is-fetching="isFetching"
    @refresh="refetch()"
  >
    <p v-if="actionError" class="dash-error" role="alert">{{ actionError }}</p>

    <div v-if="isLoading" class="dash-state">Cargando tomas…</div>
    <div v-else-if="isError" class="dash-state dash-state--error">
      No se pudo cargar la agenda de medicamentos.
    </div>
    <div v-else-if="doses.length === 0 && asNeeded.length === 0" class="dash-state">
      No hay medicamentos programados para hoy.
    </div>

    <template v-else>
      <ul v-if="doses.length > 0" class="item-list">
        <li
          v-for="dose in doses"
          :key="`${dose.medication_id}-${dose.scheduled_time}`"
          class="item-row"
          :class="{ 'item-row--done': dose.status === 'given' }"
        >
          <div class="item-info">
            <span class="item-time">{{ dose.scheduled_time }}</span>
            <div class="item-text">
              <p class="item-name">{{ dose.name }} · {{ dose.pet_name }}</p>
              <div class="item-meta">
                <span class="item-detail">{{ dose.dose }}</span>
                <StatusPill :label="pillFor(dose.status).label" :tone="pillFor(dose.status).tone" />
              </div>
            </div>
          </div>
          <div class="item-actions">
            <template v-if="dose.status === 'pending' || dose.status === 'missed'">
              <ActionButton
                variant="subtle"
                size="sm"
                :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
                @click="markDose(dose, 'given')"
              >
                <IconCheck :size="14" :stroke-width="2" aria-hidden="true" />
                Administrar
              </ActionButton>
              <ActionButton
                variant="ghost"
                size="sm"
                :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
                @click="markDose(dose, 'skipped')"
              >
                <IconX :size="14" :stroke-width="2" aria-hidden="true" />
                Omitir
              </ActionButton>
            </template>
            <ActionButton
              v-else
              variant="ghost"
              size="sm"
              :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
              @click="undoDose(dose)"
            >
              Deshacer
            </ActionButton>
          </div>
        </li>
      </ul>

      <div v-if="asNeeded.length > 0" class="as-needed-block">
        <h3 class="sub-title">A demanda</h3>
        <ul class="item-list">
          <li v-for="med in asNeeded" :key="med.id" class="item-row">
            <div class="item-info">
              <div class="item-text">
                <p class="item-name">{{ med.name }} · {{ med.pet_name }}</p>
                <p class="item-detail">{{ med.dose }}</p>
              </div>
            </div>
            <ActionButton
              variant="subtle"
              size="sm"
              :disabled="busyKey === med.id"
              @click="logAsNeeded(med.id)"
            >
              <IconPlus :size="14" :stroke-width="2" aria-hidden="true" />
              Registrar toma
            </ActionButton>
          </li>
        </ul>
      </div>
    </template>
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

.as-needed-block {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border-light);
}

.sub-title {
  margin: 0;
  font-size: var(--text-xs);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-tertiary);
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
