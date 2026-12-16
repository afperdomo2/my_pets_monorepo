<script setup lang="ts">
import { computed } from 'vue'
import {
  IconAlertTriangle,
  IconChartBar,
  IconPaw,
  IconShieldCheck,
} from '@tabler/icons-vue'
import type { CoverageSummary } from '@/types/report'
import { calculateCoveragePercent } from '@/utils/report'

const props = defineProps<{
  summary: CoverageSummary
}>()

const cards = computed(() => {
  const percent = calculateCoveragePercent(
    props.summary.up_to_date_items,
    props.summary.total_required_items,
  )

  return [
    {
      key: 'total',
      label: 'Mascotas registradas',
      value: String(props.summary.total_pets),
      detail:
        props.summary.total_pets > 0
          ? `${props.summary.up_to_date_pets} al día`
          : 'Sin mascotas aún',
      icon: IconPaw,
      tone: 'accent',
    },
    {
      key: 'up_to_date',
      label: 'Mascotas al día',
      value: String(props.summary.up_to_date_pets),
      detail: `de ${props.summary.total_pets} registradas`,
      icon: IconShieldCheck,
      tone: 'green',
    },
    {
      key: 'overdue',
      label: 'Con vencidos',
      value: String(props.summary.pets_with_overdue),
      detail: `${props.summary.pets_with_missing} con faltantes`,
      icon: IconAlertTriangle,
      tone: 'red',
    },
    {
      key: 'coverage',
      label: 'Cobertura preventiva',
      value: percent === null ? '—' : `${percent}%`,
      detail:
        props.summary.total_required_items > 0
          ? `${props.summary.up_to_date_items} de ${props.summary.total_required_items} ítems al día`
          : 'Sin ítems obligatorios',
      icon: IconChartBar,
      tone: 'orange',
    },
  ]
})
</script>

<template>
  <div class="summary-grid">
    <article
      v-for="card in cards"
      :key="card.key"
      class="summary-card"
      :class="`summary-card--${card.tone}`"
    >
      <div class="card-icon">
        <component :is="card.icon" :size="20" :stroke-width="1.75" />
      </div>
      <div class="card-content">
        <p class="card-label">{{ card.label }}</p>
        <p class="card-value">{{ card.value }}</p>
        <p class="card-detail">{{ card.detail }}</p>
      </div>
    </article>
  </div>
</template>

<style scoped>
.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-4);
}

.summary-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  box-shadow: var(--shadow-xs);
}

.card-icon {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.summary-card--accent .card-icon {
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}

.summary-card--green .card-icon {
  background: #edf5f0;
  color: #3d7a5f;
}

.summary-card--red .card-icon {
  background: #fdf1f1;
  color: #b91c1c;
}

.summary-card--orange .card-icon {
  background: var(--color-secondary-light);
  color: var(--color-secondary);
}

.card-content {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.card-label {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.card-value {
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.1;
}

.card-detail {
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  line-height: 1.4;
}

@media (max-width: 64em) {
  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 37.5em) {
  .summary-grid {
    grid-template-columns: 1fr;
  }
}
</style>
