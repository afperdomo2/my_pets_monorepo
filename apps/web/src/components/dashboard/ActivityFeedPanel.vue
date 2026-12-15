<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { IconActivity, IconRefresh } from '@tabler/icons-vue'
import { useActivityFeed } from '@/composables/useActivity'

const perPage = computed(() => 6)
const { items, total, isLoading, isError, isFetching, refetch } = useActivityFeed({ perPage })

const typeIcons: Record<string, string> = {
  pet: '🐾',
  weight: '⚖️',
  health_record: '💉',
  vaccine_application: '💉',
  exam: '🩺',
  medication_log: '💊',
  care_log: '✅',
  expense: '💵',
  appointment: '📅',
}

function formatWhen(value: string): string {
  const date = new Date(value)
  return date.toLocaleString('es-ES', {
    day: '2-digit',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}
</script>

<template>
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconActivity :size="18" :stroke-width="1.75" />
        Actividad reciente
      </h2>
      <button type="button" class="btn-refresh" :disabled="isFetching" aria-label="Actualizar" @click="refetch()">
        <IconRefresh :size="16" :class="{ spinning: isFetching }" />
      </button>
    </div>

    <div v-if="isLoading" class="panel-state">Cargando actividad…</div>
    <div v-else-if="isError" class="panel-state panel-state--error">No se pudo cargar la actividad.</div>
    <div v-else-if="items.length === 0" class="panel-state">Todavía no hay actividad registrada.</div>
    <ul v-else class="activity-list">
      <li v-for="item in items" :key="item.id" class="activity-row">
        <span class="activity-icon" aria-hidden="true">{{ typeIcons[item.type] ?? '🐾' }}</span>
        <div class="activity-body">
          <p class="activity-title">{{ item.title }}</p>
          <p v-if="item.description" class="activity-desc">{{ item.description }}</p>
          <span class="activity-time">{{ formatWhen(item.occurred_at) }}</span>
        </div>
      </li>
    </ul>

    <div class="panel-footer">
      <RouterLink to="/activity" class="btn-secondary">
        Ver toda la actividad ({{ total }})
      </RouterLink>
    </div>
  </section>
</template>

<style scoped>
.panel {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  box-shadow: var(--shadow-sm);
}
.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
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
.btn-refresh {
  border: 1px solid var(--color-border-light);
  background: var(--color-surface);
  color: var(--color-text-tertiary);
  border-radius: var(--radius-md);
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
.spinning {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
.panel-state {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.panel-state--error {
  color: var(--color-error);
}
.activity-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.activity-row {
  display: flex;
  gap: var(--space-3);
  align-items: flex-start;
  padding-bottom: var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
}
.activity-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.activity-icon {
  font-size: 1.1rem;
  line-height: 1.4;
  flex-shrink: 0;
}
.activity-body {
  min-width: 0;
}
.activity-title {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
  line-height: 1.4;
}
.activity-desc {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.activity-time {
  display: block;
  margin-top: 2px;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.panel-footer {
  padding-top: var(--space-2);
}
.btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: 600;
  text-decoration: none;
}
</style>
