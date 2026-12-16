<script setup lang="ts">
import { computed, type Component } from 'vue'
import { IconPlus, IconRefresh } from '@tabler/icons-vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import PerPageSelector from '@/components/ui/PerPageSelector.vue'
import RecordsSkeleton from './RecordsSkeleton.vue'

const props = withDefaults(
  defineProps<{
    title: string
    icon: Component
    total: number
    totalPages: number
    loading?: boolean
    error?: boolean
    empty?: boolean
    emptyText: string
    emptyActionLabel: string
    perPageOptions?: number[]
  }>(),
  {
    loading: false,
    error: false,
    empty: false,
    perPageOptions: () => [10, 25, 50],
  },
)

const page = defineModel<number>('page', { required: true })
const perPage = defineModel<number>('perPage', { required: true })

const emit = defineEmits<{
  refresh: []
  create: []
}>()

const recordsLabel = computed(() =>
  props.total === 1 ? '1 registro' : `${props.total} registros`,
)
</script>

<template>
  <section class="health-panel">
    <header class="panel-header">
      <div class="panel-header__left">
        <h2 class="panel-title">
          <component :is="icon" :size="20" :stroke-width="1.75" aria-hidden="true" />
          {{ title }}
        </h2>
        <span class="panel-count">{{ recordsLabel }}</span>
      </div>

      <div class="panel-header__actions">
        <button
          type="button"
          class="btn-icon"
          :disabled="loading"
          title="Refrescar"
          aria-label="Refrescar"
          @click="emit('refresh')"
        >
          <IconRefresh
            :size="18"
            :stroke-width="2"
            aria-hidden="true"
            :class="{ spin: loading }"
          />
        </button>
        <button type="button" class="btn-add" @click="emit('create')">
          <IconPlus :size="16" :stroke-width="2.5" aria-hidden="true" />
          Registrar
        </button>
      </div>
    </header>

    <RecordsSkeleton v-if="loading" />

    <div v-else-if="error" class="panel-state panel-state--error" role="alert">
      <p class="panel-state__text">Error al cargar los registros</p>
      <button type="button" class="btn-retry" @click="emit('refresh')">Reintentar</button>
    </div>

    <div v-else-if="empty" class="panel-state">
      <div class="panel-state__icon" aria-hidden="true">
        <component :is="icon" :size="32" :stroke-width="1.5" />
      </div>
      <p class="panel-state__text">{{ emptyText }}</p>
      <button type="button" class="btn-add-empty" @click="emit('create')">
        <IconPlus :size="16" :stroke-width="2.5" aria-hidden="true" />
        {{ emptyActionLabel }}
      </button>
    </div>

    <div v-else class="panel-list">
      <slot />
    </div>

    <footer v-if="!loading && !error && !empty" class="panel-footer">
      <PerPageSelector v-model="perPage" :options="perPageOptions" />
      <AppPagination
        :current-page="page"
        :total-pages="totalPages"
        :total-items="total"
        :per-page="perPage"
        @update:page="page = $event"
      />
    </footer>
  </section>
</template>

<style scoped>
.health-panel {
  container-type: inline-size;
  container-name: health-panel;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.panel-header__left {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-width: 0;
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

.panel-count {
  font-size: var(--text-xs);
  font-weight: 500;
  color: var(--color-text-tertiary);
}

.panel-header__actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.btn-icon {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  background: transparent;
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  transition:
    background var(--transition-fast),
    color var(--transition-fast),
    border-color var(--transition-fast);
}

.btn-icon:hover:not(:disabled) {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
  border-color: var(--color-accent);
}

.btn-icon:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-icon .spin {
  animation: spin 0.8s linear infinite;
}

.btn-add {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  min-height: 36px;
  padding: var(--space-2) var(--space-4);
  background: var(--color-accent);
  color: #fff;
  border: 1px solid var(--color-accent);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast);
}

.btn-add:hover {
  background: var(--color-accent-hover);
}

.panel-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.panel-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border-light);
}

.panel-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-3);
  padding: var(--space-10) var(--space-4);
  text-align: center;
  color: var(--color-text-tertiary);
}

.panel-state__icon {
  width: 64px;
  height: 64px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--radius-full);
  background: var(--color-bg-alt);
  color: var(--color-text-tertiary);
}

.panel-state__text {
  margin: 0;
  font-size: var(--text-sm);
}

.panel-state--error .panel-state__text {
  color: var(--color-error);
}

.btn-add-empty {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
  border: 1px solid var(--color-accent);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
}

.btn-retry {
  padding: var(--space-2) var(--space-4);
  background: var(--color-accent);
  color: #fff;
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
}

.btn-icon:focus-visible,
.btn-add:focus-visible,
.btn-add-empty:focus-visible,
.btn-retry:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@container health-panel (max-width: 480px) {
  .panel-footer {
    flex-direction: column;
    align-items: stretch;
    gap: var(--space-3);
  }
}

@media (prefers-reduced-motion: reduce) {
  .btn-icon,
  .btn-icon .spin,
  .btn-add {
    animation: none;
    transition: none;
  }
}
</style>
