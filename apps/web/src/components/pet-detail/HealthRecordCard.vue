<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  IconAlertTriangle,
  IconCircleCheck,
  IconCircleMinus,
  IconClock,
  IconDroplet,
  IconEdit,
  IconPill,
  IconTrash,
  IconVaccine,
} from '@tabler/icons-vue'
import StatusBadge from './StatusBadge.vue'
import type { HealthRecord } from '@/types'
import { formatDateOnly } from '@/utils/date'
import {
  NextDoseStatus,
  canApplyDose,
  formatDosesText,
  getDoseProgress,
  getNextDoseStatus,
  isInternalDeworming,
} from '@/utils/healthRecord'

const props = defineProps<{
  record: HealthRecord
  category: 'vaccine' | 'deworming'
  applying?: boolean
  updating?: boolean
  deleting?: boolean
}>()

const emit = defineEmits<{
  apply: [record: HealthRecord]
  edit: [record: HealthRecord]
  delete: [record: HealthRecord]
}>()

const isVaccine = computed(() => props.category === 'vaccine')
const isInternal = computed(
  () => props.category === 'deworming' && isInternalDeworming(props.record.name),
)

const typeIcon = computed<Component>(() => {
  if (isVaccine.value) return IconVaccine
  return isInternal.value ? IconPill : IconDroplet
})

const typeLabel = computed(() => (isInternal.value ? 'Interno' : 'Externo'))

const nextDose = computed(() => getNextDoseStatus(props.record.next_dose_date))

const statusIcon = computed<Component>(() => {
  switch (nextDose.value.status) {
    case NextDoseStatus.Overdue:
      return IconAlertTriangle
    case NextDoseStatus.Upcoming:
      return IconClock
    case NextDoseStatus.UpToDate:
      return IconCircleCheck
    default:
      return IconCircleMinus
  }
})

const dosesText = computed(() => formatDosesText(props.record))
const doseProgress = computed(() => getDoseProgress(props.record))
const canApply = computed(() => canApplyDose(props.record))

const lastApplicationDate = computed(() =>
  formatDateOnly(props.record.last_dose_date ?? props.record.application_date),
)
const nextDoseDate = computed(() =>
  formatDateOnly(props.record.next_dose_date, 'Sin próxima dosis'),
)
</script>

<template>
  <article class="record-card" :class="`record-card--${category}`">
    <div class="record-card__header">
      <div
        class="record-card__type-icon"
        :class="isVaccine ? 'record-card__type-icon--vaccine' : 'record-card__type-icon--deworming'"
        aria-hidden="true"
      >
        <component :is="typeIcon" :size="20" :stroke-width="1.75" />
      </div>

      <div class="record-card__heading">
        <div class="record-card__title-row">
          <h3 class="record-card__name">{{ record.name }}</h3>
          <StatusBadge :tone="nextDose.tone" :icon="statusIcon">
            {{ nextDose.label }}
          </StatusBadge>
          <StatusBadge v-if="!isVaccine" tone="info" :icon="typeIcon">
            {{ typeLabel }}
          </StatusBadge>
        </div>
        <p v-if="record.notes" class="record-card__notes" :title="record.notes">
          {{ record.notes }}
        </p>
      </div>

      <div class="record-card__actions">
        <button
          v-if="canApply"
          type="button"
          class="btn-apply"
          :disabled="applying"
          :aria-label="`Aplicar dosis de ${record.name}`"
          @click="emit('apply', record)"
        >
          <IconVaccine :size="15" :stroke-width="2" aria-hidden="true" />
          Aplicar dosis
        </button>
        <button
          type="button"
          class="icon-btn"
          :disabled="updating"
          :aria-label="`Editar ${record.name}`"
          title="Editar"
          @click="emit('edit', record)"
        >
          <IconEdit :size="16" :stroke-width="2" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="icon-btn icon-btn--danger"
          :disabled="deleting"
          :aria-label="`Eliminar ${record.name}`"
          title="Eliminar"
          @click="emit('delete', record)"
        >
          <IconTrash :size="16" :stroke-width="2" aria-hidden="true" />
        </button>
      </div>
    </div>

    <dl class="record-card__meta">
      <div class="meta-item">
        <dt class="meta-label">Última aplicación</dt>
        <dd class="meta-value">{{ lastApplicationDate }}</dd>
      </div>

      <div class="meta-item">
        <dt class="meta-label">Próxima dosis</dt>
        <dd class="meta-value" :class="`meta-value--${nextDose.tone}`">
          <span>{{ nextDoseDate }}</span>
          <span v-if="nextDose.hint" class="meta-hint">{{ nextDose.hint }}</span>
        </dd>
      </div>

      <div class="meta-item meta-item--doses">
        <dt class="meta-label">Dosis</dt>
        <dd class="meta-value meta-value--doses">
          <span>{{ dosesText }}</span>
          <span v-if="doseProgress.length" class="dose-dots" aria-hidden="true">
            <span
              v-for="(filled, index) in doseProgress"
              :key="index"
              class="dose-dot"
              :class="{ 'dose-dot--filled': filled }"
            />
          </span>
        </dd>
      </div>
    </dl>
  </article>
</template>

<style scoped>
.record-card {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-4) var(--space-5);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-xs);
  transition:
    border-color var(--transition-fast),
    box-shadow var(--transition-fast);
}

.record-card:hover {
  border-color: var(--color-border);
  box-shadow: var(--shadow-sm);
}

.record-card__header {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
}

.record-card__type-icon {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-md);
}

.record-card__type-icon--vaccine {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}

.record-card__type-icon--deworming {
  background: var(--color-secondary-light);
  color: #a85a34;
}

.record-card__heading {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.record-card__title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-2);
}

.record-card__name {
  margin: 0;
  font-family: var(--font-body);
  font-size: var(--text-base);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}

.record-card__notes {
  margin: 0;
  font-size: var(--text-sm);
  line-height: 1.45;
  color: var(--color-text-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}

.record-card__actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-shrink: 0;
}

.btn-apply {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  min-height: 36px;
  padding: var(--space-2) var(--space-3);
  background: var(--color-accent);
  color: #fff;
  border: 1px solid var(--color-accent);
  border-radius: var(--radius-md);
  font-size: var(--text-xs);
  font-weight: 600;
  white-space: nowrap;
  transition:
    background var(--transition-fast),
    border-color var(--transition-fast);
}

.btn-apply:hover:not(:disabled) {
  background: var(--color-accent-hover);
  border-color: var(--color-accent-hover);
}

.btn-apply:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.icon-btn {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  background: transparent;
  color: var(--color-text-tertiary);
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  transition:
    background var(--transition-fast),
    color var(--transition-fast),
    border-color var(--transition-fast);
}

.icon-btn:hover:not(:disabled) {
  background: var(--color-bg-alt);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.icon-btn--danger:hover:not(:disabled) {
  background: var(--color-error-light);
  border-color: var(--color-error-border);
  color: var(--color-error);
}

.icon-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.btn-apply:focus-visible,
.icon-btn:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

.record-card__meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-3) var(--space-4);
  margin: 0;
  padding-top: var(--space-3);
  border-top: 1px solid var(--color-border-light);
}

.meta-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.meta-label {
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--color-text-tertiary);
}

.meta-value {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-1) var(--space-2);
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}

.meta-value--danger {
  color: #b91c1c;
  font-weight: 600;
}

.meta-value--warning {
  color: #96572b;
  font-weight: 600;
}

.meta-hint {
  font-size: var(--text-xs);
  font-weight: 500;
  opacity: 0.85;
}

.meta-value--doses {
  align-items: center;
  gap: var(--space-2);
}

.dose-dots {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.dose-dot {
  width: 7px;
  height: 7px;
  border-radius: var(--radius-full);
  background: var(--color-border);
}

.dose-dot--filled {
  background: var(--color-accent);
}

@container health-panel (max-width: 640px) {
  .record-card {
    padding: var(--space-4);
  }

  .record-card__header {
    flex-wrap: wrap;
  }

  .record-card__actions {
    width: 100%;
    justify-content: flex-end;
  }

  .btn-apply {
    margin-right: auto;
  }

  .record-card__meta {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .meta-item--doses {
    grid-column: 1 / -1;
  }
}

@container health-panel (max-width: 400px) {
  .record-card__meta {
    grid-template-columns: 1fr;
  }
}

@media (prefers-reduced-motion: reduce) {
  .record-card,
  .btn-apply,
  .icon-btn {
    transition: none;
  }
}
</style>
