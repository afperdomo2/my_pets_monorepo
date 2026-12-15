<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconPill, IconRefresh } from '@tabler/icons-vue'
import {
  useTodayMedications,
  useCreateMedicationLog,
  useDeleteMedicationLog,
  todayLocalDate,
} from '@/composables/useMedications'
import { DOSE_STATUS_LABELS } from '@/constants/medication'
import type { TodayDose } from '@/types/medication'

const today = ref(todayLocalDate())
const { data, isLoading, isError, isFetching, refetch } = useTodayMedications(today)
const createLog = useCreateMedicationLog()
const deleteLog = useDeleteMedicationLog()

const busyKey = ref<string | null>(null)
const actionError = ref('')

const doses = computed<TodayDose[]>(() => {
  const list = data.value?.doses ?? []
  return [...list].sort((a, b) => {
    if (a.pet_name !== b.pet_name) return a.pet_name.localeCompare(b.pet_name)
    return a.scheduled_time.localeCompare(b.scheduled_time)
  })
})
const asNeeded = computed(() => data.value?.as_needed ?? [])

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
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconPill :size="18" :stroke-width="1.75" />
        Tomas de hoy
      </h2>
      <button type="button" class="btn-refresh" :disabled="isFetching" aria-label="Actualizar" @click="refetch()">
        <IconRefresh :size="16" :class="{ spinning: isFetching }" />
      </button>
    </div>

    <p v-if="actionError" class="panel-error" role="alert">{{ actionError }}</p>

    <div v-if="isLoading" class="panel-state">Cargando tomas…</div>
    <div v-else-if="isError" class="panel-state panel-state--error">
      No se pudo cargar la agenda de medicamentos.
    </div>
    <div v-else-if="doses.length === 0 && asNeeded.length === 0" class="panel-state">
      No hay medicamentos programados para hoy.
    </div>

    <template v-else>
      <ul v-if="doses.length > 0" class="dose-list">
        <li v-for="dose in doses" :key="`${dose.medication_id}-${dose.scheduled_time}`" class="dose-row">
          <div class="dose-info">
            <span class="dose-time">{{ dose.scheduled_time }}</span>
            <div>
              <p class="dose-name">{{ dose.name }} · {{ dose.pet_name }}</p>
              <p class="dose-detail">{{ dose.dose }}</p>
            </div>
          </div>
          <div class="dose-actions">
            <span class="dose-status" :class="`dose-status--${dose.status}`">
              {{ DOSE_STATUS_LABELS[dose.status] ?? dose.status }}
            </span>
            <template v-if="dose.status === 'pending' || dose.status === 'missed'">
              <button
                type="button"
                class="btn-given"
                :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
                @click="markDose(dose, 'given')"
              >
                Administrado
              </button>
              <button
                type="button"
                class="btn-skip"
                :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
                @click="markDose(dose, 'skipped')"
              >
                Omitir
              </button>
            </template>
            <button
              v-else
              type="button"
              class="btn-undo"
              :disabled="busyKey === `${dose.medication_id}-${dose.scheduled_time}`"
              @click="undoDose(dose)"
            >
              Deshacer
            </button>
          </div>
        </li>
      </ul>

      <div v-if="asNeeded.length > 0" class="as-needed-block">
        <h3 class="sub-title">A demanda</h3>
        <ul class="dose-list">
          <li v-for="med in asNeeded" :key="med.id" class="dose-row">
            <div class="dose-info">
              <div>
                <p class="dose-name">{{ med.name }} · {{ med.pet_name }}</p>
                <p class="dose-detail">{{ med.dose }}</p>
              </div>
            </div>
            <button
              type="button"
              class="btn-given"
              :disabled="busyKey === med.id"
              @click="logAsNeeded(med.id)"
            >
              Registrar toma
            </button>
          </li>
        </ul>
      </div>
    </template>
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
.dose-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.dose-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
  padding-bottom: var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
}
.dose-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.dose-info {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
}
.dose-time {
  font-size: var(--text-sm);
  font-weight: 700;
  color: var(--color-text-secondary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-md);
  padding: var(--space-1) var(--space-2);
  min-width: 52px;
  text-align: center;
}
.dose-name {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.dose-detail {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.dose-actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.dose-status {
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}
.dose-status--given {
  background: #dcfce7;
  color: #166534;
}
.dose-status--skipped {
  background: #fef9c3;
  color: #854d0e;
}
.dose-status--missed {
  background: #fee2e2;
  color: #991b1b;
}
.dose-status--pending {
  background: #dbeafe;
  color: #1e40af;
}
.btn-given,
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
.btn-given {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-text-inverse);
}
.btn-given:disabled,
.btn-skip:disabled,
.btn-undo:disabled {
  opacity: 0.5;
  cursor: default;
}
.as-needed-block {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.sub-title {
  margin: 0;
  font-size: var(--text-xs);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-tertiary);
}
</style>
