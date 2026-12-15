<script setup lang="ts">
withDefaults(
  defineProps<{
    label: string
    tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info'
  }>(),
  { tone: 'neutral' },
)
</script>

<template>
  <span class="status-pill" :class="`status-pill--${tone}`">
    <span class="status-pill__dot" aria-hidden="true" />
    <span>{{ label }}</span>
  </span>
</template>

<style scoped>
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 9px;
  border: 1px solid transparent;
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  line-height: 1.5;
  white-space: nowrap;
  color: var(--color-text-secondary);
  background: var(--color-bg-alt);
}

.status-pill__dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-text-tertiary);
  flex-shrink: 0;
}

.status-pill--success {
  background: transparent;
  border-color: var(--color-border);
  color: var(--color-text-secondary);
}

.status-pill--success .status-pill__dot {
  background: var(--color-accent-muted);
}

.status-pill--info {
  background: var(--color-info-soft);
  border-color: var(--color-info-border);
  color: var(--color-info);
}

.status-pill--info .status-pill__dot {
  background: currentColor;
}

.status-pill--warning {
  background: transparent;
  border-color: var(--color-warning-border);
  color: var(--color-warning);
}

.status-pill--warning .status-pill__dot {
  background: currentColor;
}

.status-pill--danger {
  background: transparent;
  border-color: var(--color-danger-border);
  color: var(--color-danger);
}

.status-pill--danger .status-pill__dot {
  background: currentColor;
}

.status-pill--neutral .status-pill__dot {
  background: var(--color-text-tertiary);
}
</style>
