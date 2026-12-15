<script setup lang="ts">
import { computed } from 'vue'
import {
  getCoverageItemStatusLabel,
  getPetCoverageStatusLabel,
} from '@/constants/report'

const props = withDefaults(
  defineProps<{
    status: string
    kind?: 'item' | 'pet'
  }>(),
  { kind: 'item' },
)

const label = computed(() =>
  props.kind === 'pet'
    ? getPetCoverageStatusLabel(props.status)
    : getCoverageItemStatusLabel(props.status),
)

const badgeClass = computed(() => `status-badge--${props.status}`)
</script>

<template>
  <span class="status-badge" :class="badgeClass">{{ label }}</span>
</template>

<style scoped>
.status-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px var(--space-3);
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.status-badge--up_to_date {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}

.status-badge--overdue {
  background: var(--color-error-light);
  color: #b91c1c;
}

.status-badge--missing,
.status-badge--incomplete {
  background: #fff7e6;
  color: #9a5b13;
}

.status-badge--no_requirements {
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}
</style>
