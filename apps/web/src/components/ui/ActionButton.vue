<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'subtle' | 'ghost' | 'primary' | 'danger'
    size?: 'sm' | 'md'
    type?: 'button' | 'submit'
  }>(),
  { variant: 'subtle', size: 'sm', type: 'button' },
)
</script>

<template>
  <button
    :type="type"
    class="action-btn"
    :class="[`action-btn--${variant}`, `action-btn--${size}`]"
  >
    <slot />
  </button>
</template>

<style scoped>
.action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border-radius: var(--radius-md);
  font-family: var(--font-body);
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  transition:
    background var(--transition-fast),
    border-color var(--transition-fast),
    color var(--transition-fast);
}

.action-btn--sm {
  min-height: 34px;
  padding: 6px 12px;
  font-size: var(--text-xs);
}

.action-btn--md {
  min-height: 40px;
  padding: 8px 16px;
  font-size: var(--text-sm);
}

.action-btn--subtle {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
}

.action-btn--subtle:hover:not(:disabled) {
  background: var(--color-accent-light);
  border-color: var(--color-accent-muted);
  color: var(--color-accent-dark);
}

.action-btn--ghost {
  background: transparent;
  border: 1px solid transparent;
  color: var(--color-text-secondary);
}

.action-btn--ghost:hover:not(:disabled) {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.action-btn--primary {
  background: var(--color-accent);
  border: 1px solid var(--color-accent);
  color: var(--color-text-inverse);
}

.action-btn--primary:hover:not(:disabled) {
  background: var(--color-accent-hover);
}

.action-btn--danger {
  background: transparent;
  border: 1px solid transparent;
  color: var(--color-danger);
}

.action-btn--danger:hover:not(:disabled) {
  background: var(--color-danger-soft);
}

.action-btn:disabled {
  opacity: 0.5;
  cursor: default;
}

@media (max-width: 600px) {
  .action-btn--sm {
    min-height: 40px;
    padding: 8px 12px;
  }
}
</style>
