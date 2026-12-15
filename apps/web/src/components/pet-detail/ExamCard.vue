<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  IconCheck,
  IconEdit,
  IconEye,
  IconFileText,
  IconStethoscope,
  IconTrash,
} from '@tabler/icons-vue'
import StatusBadge from './StatusBadge.vue'
import { getExamStatusLabel } from '@/constants/exam'
import { ExamStatus, type Exam, type ExamStatusType } from '@/types/exam'
import { formatDateOnly } from '@/utils/date'

const props = defineProps<{
  exam: Exam
  updating?: boolean
  deleting?: boolean
}>()

const emit = defineEmits<{
  view: [exam: Exam]
  edit: [exam: Exam]
  delete: [exam: Exam]
}>()

type ExamTone = 'success' | 'warning' | 'neutral'

const STATUS_TONE: Record<ExamStatusType, ExamTone> = {
  [ExamStatus.Scheduled]: 'warning',
  [ExamStatus.Completed]: 'success',
}

const STATUS_ICON: Record<ExamStatusType, Component> = {
  [ExamStatus.Scheduled]: IconFileText,
  [ExamStatus.Completed]: IconCheck,
}

const statusTone = computed<ExamTone>(() => STATUS_TONE[props.exam.status] ?? 'neutral')
const statusIcon = computed<Component>(() => STATUS_ICON[props.exam.status] ?? IconFileText)
const statusLabel = computed(() => getExamStatusLabel(props.exam.status))

const dates = computed(() => {
  const items: Array<{ label: string; value: string }> = []
  if (props.exam.scheduled_date) {
    items.push({ label: 'Programado', value: formatDateOnly(props.exam.scheduled_date) })
  }
  if (props.exam.completed_date) {
    items.push({ label: 'Realizado', value: formatDateOnly(props.exam.completed_date) })
  }
  return items
})
</script>

<template>
  <article class="exam-card">
    <div class="exam-card__header">
      <div class="exam-card__icon" aria-hidden="true">
        <IconStethoscope :size="20" :stroke-width="1.75" />
      </div>

      <div class="exam-card__heading">
        <div class="exam-card__title-row">
          <h3 class="exam-card__name">{{ exam.name }}</h3>
          <StatusBadge :tone="statusTone" :icon="statusIcon">
            {{ statusLabel }}
          </StatusBadge>
        </div>
        <p v-if="exam.reason" class="exam-card__description">
          <span class="exam-card__description-label">Motivo:</span>
          {{ exam.reason }}
        </p>
        <p v-if="exam.notes" class="exam-card__notes" :title="exam.notes">
          <span class="exam-card__description-label">Notas:</span>
          {{ exam.notes }}
        </p>
      </div>

      <div class="exam-card__actions">
        <button
          type="button"
          class="btn-results"
          :aria-label="`Ver resultados de ${exam.name}`"
          @click="emit('view', exam)"
        >
          <IconEye :size="15" :stroke-width="2" aria-hidden="true" />
          Ver resultados
        </button>
        <button
          type="button"
          class="icon-btn"
          :disabled="updating"
          :aria-label="`Editar ${exam.name}`"
          title="Editar"
          @click="emit('edit', exam)"
        >
          <IconEdit :size="16" :stroke-width="2" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="icon-btn icon-btn--danger"
          :disabled="deleting"
          :aria-label="`Eliminar ${exam.name}`"
          title="Eliminar"
          @click="emit('delete', exam)"
        >
          <IconTrash :size="16" :stroke-width="2" aria-hidden="true" />
        </button>
      </div>
    </div>

    <dl v-if="dates.length" class="exam-card__meta">
      <div v-for="item in dates" :key="item.label" class="meta-item">
        <dt class="meta-label">{{ item.label }}</dt>
        <dd class="meta-value">{{ item.value }}</dd>
      </div>
    </dl>
  </article>
</template>

<style scoped>
.exam-card {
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

.exam-card:hover {
  border-color: var(--color-border);
  box-shadow: var(--shadow-sm);
}

.exam-card__header {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
}

.exam-card__icon {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-md);
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}

.exam-card__heading {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}

.exam-card__title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-2);
}

.exam-card__name {
  margin: 0;
  font-family: var(--font-body);
  font-size: var(--text-base);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}

.exam-card__description,
.exam-card__notes {
  margin: 0;
  font-size: var(--text-sm);
  line-height: 1.45;
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}

.exam-card__notes {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.exam-card__description-label {
  font-weight: 600;
  color: var(--color-text-tertiary);
}

.exam-card__actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-shrink: 0;
}

.btn-results {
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

.btn-results:hover:not(:disabled) {
  background: var(--color-accent-hover);
  border-color: var(--color-accent-hover);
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

.btn-results:focus-visible,
.icon-btn:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

.exam-card__meta {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, max-content));
  gap: var(--space-3) var(--space-8);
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
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
}

@container health-panel (max-width: 640px) {
  .exam-card {
    padding: var(--space-4);
  }

  .exam-card__header {
    flex-wrap: wrap;
  }

  .exam-card__actions {
    width: 100%;
    justify-content: flex-end;
  }

  .btn-results {
    margin-right: auto;
  }

  .exam-card__meta {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-3) var(--space-4);
  }
}

@container health-panel (max-width: 400px) {
  .exam-card__meta {
    grid-template-columns: 1fr;
  }
}

@media (prefers-reduced-motion: reduce) {
  .exam-card,
  .btn-results,
  .icon-btn {
    transition: none;
  }
}
</style>
