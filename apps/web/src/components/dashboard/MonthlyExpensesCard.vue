<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { IconCash } from '@tabler/icons-vue'
import { useExpenseSummary } from '@/composables/useExpenses'
import { formatMoney, getExpenseCategoryLabel } from '@/constants/expense'

const now = new Date()
const year = now.getFullYear()
const monthIndex = now.getMonth()
const mm = String(monthIndex + 1).padStart(2, '0')
const lastDay = new Date(year, monthIndex + 1, 0).getDate()
const from = computed(() => `${year}-${mm}-01`)
const to = computed(() => `${year}-${mm}-${String(lastDay).padStart(2, '0')}`)

const { data, isLoading, isError } = useExpenseSummary({ from, to })
const currencies = computed(() => data.value?.currencies ?? [])
</script>

<template>
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconCash :size="18" :stroke-width="1.75" />
        Gastos del mes
      </h2>
      <RouterLink to="/expenses" class="link">Ver detalle</RouterLink>
    </div>
    <p v-if="isLoading" class="panel-state">Cargando gastos…</p>
    <p v-else-if="isError" class="panel-state panel-state--error">No se pudo cargar el resumen.</p>
    <p v-else-if="currencies.length === 0" class="panel-state">Sin gastos registrados este mes.</p>
    <div v-else class="currency-list">
      <div v-for="summary in currencies" :key="summary.currency" class="currency-card">
        <div class="currency-head">
          <span class="currency-code">{{ summary.currency }}</span>
          <strong>{{ formatMoney(summary.total_cents, summary.currency) }}</strong>
        </div>
        <ul class="cat-list">
          <li v-for="cat in summary.by_category.slice(0, 4)" :key="cat.category">
            <span>{{ getExpenseCategoryLabel(cat.category) }}</span>
            <span>{{ formatMoney(cat.total_cents, summary.currency) }}</span>
          </li>
        </ul>
      </div>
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
.link {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-accent);
  text-decoration: none;
}
.panel-state {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.panel-state--error {
  color: var(--color-error);
}
.currency-list {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: var(--space-3);
}
.currency-card {
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.currency-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.currency-code {
  font-size: var(--text-xs);
  font-weight: 700;
  color: var(--color-text-tertiary);
  letter-spacing: 0.06em;
}
.cat-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.cat-list li {
  display: flex;
  justify-content: space-between;
  gap: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}
</style>
