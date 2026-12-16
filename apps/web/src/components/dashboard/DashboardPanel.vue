<script setup lang="ts">
import type { Component } from 'vue'
import { IconRefresh } from '@tabler/icons-vue'

defineProps<{
  title: string
  icon?: Component
  refreshable?: boolean
  isFetching?: boolean
}>()

const emit = defineEmits<{
  refresh: []
}>()
</script>

<template>
  <section class="dash-panel">
    <header class="dash-panel__header">
      <h2 class="dash-panel__title">
        <component :is="icon" v-if="icon" :size="18" :stroke-width="1.75" aria-hidden="true" />
        <span>{{ title }}</span>
      </h2>
      <div class="dash-panel__actions">
        <slot name="actions" />
        <button
          v-if="refreshable"
          type="button"
          class="dash-panel__refresh"
          :disabled="isFetching"
          aria-label="Actualizar"
          @click="emit('refresh')"
        >
          <IconRefresh :size="16" :stroke-width="1.75" :class="{ 'is-spinning': isFetching }" />
        </button>
      </div>
    </header>
    <slot />
  </section>
</template>

<style scoped>
.dash-panel {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  box-shadow: var(--shadow-sm);
}

.dash-panel__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
}

.dash-panel__title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}

.dash-panel__actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-shrink: 0;
}

.dash-panel__refresh {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  color: var(--color-text-tertiary);
  cursor: pointer;
  transition:
    background var(--transition-fast),
    color var(--transition-fast);
}

.dash-panel__refresh:hover:not(:disabled) {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.dash-panel__refresh:disabled {
  opacity: 0.6;
  cursor: default;
}

.is-spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
