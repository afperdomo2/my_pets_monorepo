<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{
  tone?: 'success' | 'warning' | 'danger' | 'neutral' | 'info'
  icon?: Component
}>()
</script>

<template>
  <span class="status-badge" :class="`status-badge--${tone ?? 'neutral'}`">
    <component
      :is="icon"
      v-if="icon"
      :size="12"
      :stroke-width="2.5"
      aria-hidden="true"
    />
    <slot />
  </span>
</template>

<style scoped>
.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px var(--space-3);
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  line-height: 1.3;
  white-space: nowrap;
}

.status-badge--success {
  background: var(--color-success-soft);
  color: #256b46;
}

.status-badge--warning {
  background: var(--color-secondary-light);
  color: #96572b;
}

.status-badge--danger {
  background: var(--color-error-light);
  color: #b91c1c;
}

.status-badge--neutral {
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}

.status-badge--info {
  background: #e0f2fe;
  color: #075985;
}
</style>
