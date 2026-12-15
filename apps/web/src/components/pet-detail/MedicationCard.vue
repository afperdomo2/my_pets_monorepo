<script setup lang="ts">
import { computed, ref } from 'vue'
import { IconEdit, IconTrash, IconChevronDown } from '@tabler/icons-vue'
import {
  describeMedicationSchedule,
  getMedicationRouteLabel,
  getMedicationStatusLabel,
} from '@/constants/medication'
import { useMedicationLogs } from '@/composables/useMedications'
import { formatDateOnly } from '@/utils/date'
import type { Medication } from '@/types/medication'

const props = defineProps<{
  medication: Medication
  pending?: boolean
}>()

const emit = defineEmits<{
  edit: []
  delete: []
  status: [status: 'active' | 'paused' | 'finished']
}>()

const showLogs = ref(false)
const medId = computed(() => props.medication.id)
const { data: logsData, isLoading: logsLoading } = useMedicationLogs(medId, showLogs)

const logs = computed(() => logsData.value ?? [])
const givenCount = computed(() => logs.value.filter((l) => l.status === 'given').length)
const skippedCount = computed(() => logs.value.filter((l) => l.status === 'skipped').length)
const adherence = computed(() => {
  const total = givenCount.value + skippedCount.value
  if (total === 0) return null
  return Math.round((givenCount.value / total) * 100)
})

const scheduleText = computed(() => describeMedicationSchedule(props.medication))
</script>

<template>
  <article class="med-card" :class="`med-card--${medication.status}`">
    <div class="med-head">
      <div class="med-title-block">
        <h3 class="med-name">{{ medication.name }}</h3>
        <p class="med-dose">{{ medication.dose }} · {{ getMedicationRouteLabel(medication.route) }}</p>
      </div>
      <span class="status-badge" :class="`status-badge--${medication.status}`">
        {{ getMedicationStatusLabel(medication.status) }}
      </span>
    </div>

    <div class="med-meta">
      <span>{{ scheduleText }}</span>
      <span>
        {{ formatDateOnly(medication.start_date) }} —
        {{ medication.end_date ? formatDateOnly(medication.end_date) : 'sin fecha de fin' }}
      </span>
      <span v-if="medication.prescriber">Indicado por {{ medication.prescriber }}</span>
    </div>

    <p v-if="medication.reason" class="med-note"><strong>Motivo:</strong> {{ medication.reason }}</p>
    <p v-if="medication.instructions" class="med-note">
      <strong>Indicaciones:</strong> {{ medication.instructions }}
    </p>

    <div class="med-actions">
      <button type="button" class="btn-link" @click="emit('edit')" :disabled="pending">
        <IconEdit :size="14" /> Editar
      </button>
      <button
        v-if="medication.status === 'active'"
        type="button"
        class="btn-link"
        :disabled="pending"
        @click="emit('status', 'paused')"
      >Pausar</button>
      <button
        v-if="medication.status === 'paused'"
        type="button"
        class="btn-link"
        :disabled="pending"
        @click="emit('status', 'active')"
      >Reanudar</button>
      <button
        v-if="medication.status !== 'finished'"
        type="button"
        class="btn-link"
        :disabled="pending"
        @click="emit('status', 'finished')"
      >Finalizar</button>
      <button
        type="button"
        class="btn-link btn-link--danger"
        :disabled="pending"
        @click="emit('delete')"
      >
        <IconTrash :size="14" /> Eliminar
      </button>
      <button
        type="button"
        class="btn-link btn-link--right"
        :aria-expanded="showLogs"
        @click="showLogs = !showLogs"
      >
        Tomas registradas
        <IconChevronDown :size="14" :class="{ 'rotate': showLogs }" />
      </button>
    </div>

    <div v-if="showLogs" class="logs-panel">
      <div v-if="adherence !== null" class="adherence">
        Adherencia: <strong>{{ adherence }}%</strong>
        ({{ givenCount }} administradas, {{ skippedCount }} omitidas)
      </div>
      <p v-if="logsLoading" class="logs-empty">Cargando tomas…</p>
      <p v-else-if="logs.length === 0" class="logs-empty">Sin tomas registradas todavía.</p>
      <ul v-else class="logs-list">
        <li v-for="log in logs" :key="log.id" class="log-row">
          <span>{{ formatDateOnly(log.scheduled_date) }} · {{ log.scheduled_time }}</span>
          <span class="log-status" :class="`log-status--${log.status}`">
            {{ log.status === 'given' ? 'Administrado' : 'Omitido' }}
          </span>
          <span v-if="log.notes" class="log-notes">{{ log.notes }}</span>
        </li>
      </ul>
    </div>
  </article>
</template>

<style scoped>
.med-card {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
  background: var(--color-surface);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.med-card--paused {
  background: var(--color-bg-alt);
}
.med-card--finished {
  opacity: 0.75;
}
.med-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
}
.med-title-block {
  min-width: 0;
}
.med-name {
  margin: 0;
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.med-dose {
  margin: 2px 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}
.status-badge {
  flex-shrink: 0;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}
.status-badge--active {
  background: #dcfce7;
  color: #166534;
}
.status-badge--paused {
  background: #fef9c3;
  color: #854d0e;
}
.status-badge--finished {
  background: var(--color-bg-alt);
  color: var(--color-text-tertiary);
}
.med-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2) var(--space-4);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.med-note {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.45;
}
.med-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
  padding-top: var(--space-2);
  border-top: 1px solid var(--color-border-light);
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
  cursor: default;
}
.btn-link--danger:hover:not(:disabled) {
  color: var(--color-error);
}
.btn-link--right {
  margin-left: auto;
}
.rotate {
  transform: rotate(180deg);
}
.logs-panel {
  border-top: 1px dashed var(--color-border-light);
  padding-top: var(--space-3);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.adherence {
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}
.logs-empty {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.logs-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.log-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2);
  align-items: center;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}
.log-status {
  padding: 1px 6px;
  border-radius: var(--radius-full);
  font-weight: 600;
}
.log-status--given {
  background: #dcfce7;
  color: #166534;
}
.log-status--skipped {
  background: #fef9c3;
  color: #854d0e;
}
.log-notes {
  color: var(--color-text-tertiary);
}
</style>
