<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { IconPlus, IconTrash, IconEdit, IconScale } from '@tabler/icons-vue'
import WeightChart from '@/components/pet-detail/WeightChart.vue'
import WeightFormModal from '@/components/pet-detail/WeightFormModal.vue'
import { useWeightEntries, useDeleteWeight } from '@/composables/useWeights'
import { useGetPet } from '@/composables/usePets'
import { formatWeight } from '@/utils/formatters'
import { formatDateOnly } from '@/utils/date'
import type { WeightEntry } from '@/types/weight'

const route = useRoute()
const petId = computed(() => String(route.params.id))
const { data: pet } = useGetPet(petId.value)
const { data: entriesData, isLoading, isError, refetch } = useWeightEntries(petId)
const deleteWeight = useDeleteWeight(petId)

const entries = computed<WeightEntry[]>(() => entriesData.value ?? [])

const period = ref<'3m' | '6m' | '1y' | 'all'>('all')
const periods = [
  { value: '3m', label: '3 meses' },
  { value: '6m', label: '6 meses' },
  { value: '1y', label: '1 año' },
  { value: 'all', label: 'Todo' },
] as const

const chartEntries = computed(() => {
  if (period.value === 'all') return entries.value
  const months = period.value === '3m' ? 3 : period.value === '6m' ? 6 : 12
  const cutoff = new Date()
  cutoff.setMonth(cutoff.getMonth() - months)
  return entries.value.filter((entry) => new Date(entry.measured_at) >= cutoff)
})

const latest = computed(() => entries.value[entries.value.length - 1] ?? null)
const previous = computed(() => entries.value[entries.value.length - 2] ?? null)
const deltaGrams = computed(() => {
  if (!latest.value || !previous.value) return null
  return latest.value.weight_grams - previous.value.weight_grams
})
const minWeight = computed(() =>
  entries.value.length > 0 ? Math.min(...entries.value.map((e) => e.weight_grams)) : null,
)
const maxWeight = computed(() =>
  entries.value.length > 0 ? Math.max(...entries.value.map((e) => e.weight_grams)) : null,
)

const showForm = ref(false)
const entryToEdit = ref<WeightEntry | null>(null)
const entryToDelete = ref<WeightEntry | null>(null)

function openCreate() {
  entryToEdit.value = null
  showForm.value = true
}

function openEdit(entry: WeightEntry) {
  entryToEdit.value = entry
  showForm.value = true
}

async function confirmDelete() {
  if (!entryToDelete.value) return
  await deleteWeight.mutateAsync(entryToDelete.value.id)
  entryToDelete.value = null
}

function deltaLabel(grams: number): string {
  const sign = grams > 0 ? '+' : ''
  return `${sign}${formatWeight(Math.abs(grams))}`
}
</script>

<template>
  <div class="weight-view">
    <header class="weight-header">
      <div>
        <h2 class="weight-title">
          <IconScale :size="20" :stroke-width="1.75" />
          Historial de peso
        </h2>
        <p class="weight-subtitle">
          {{ pet ? `Evolución de ${pet.name}` : 'Evolución de tu mascota' }}
        </p>
      </div>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Registrar peso
      </button>
    </header>

    <div v-if="isLoading" class="state-box" role="status">Cargando historial…</div>
    <div v-else-if="isError" class="state-box state-box--error" role="alert">
      <p>No se pudo cargar el historial de peso.</p>
      <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
    </div>

    <template v-else>
      <div class="stats-row">
        <div class="stat-card">
          <span class="stat-label">Peso actual</span>
          <span class="stat-value">{{ latest ? formatWeight(latest.weight_grams) : '—' }}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">Última variación</span>
          <span
            class="stat-value"
            :class="{
              'stat-value--up': deltaGrams !== null && deltaGrams > 0,
              'stat-value--down': deltaGrams !== null && deltaGrams < 0,
            }"
          >
            {{ deltaGrams !== null ? deltaLabel(deltaGrams) : '—' }}
          </span>
        </div>
        <div class="stat-card">
          <span class="stat-label">Mínimo / Máximo</span>
          <span class="stat-value">
            {{ minWeight !== null ? formatWeight(minWeight) : '—' }} /
            {{ maxWeight !== null ? formatWeight(maxWeight) : '—' }}
          </span>
        </div>
      </div>

      <div class="period-row" role="group" aria-label="Período de la gráfica">
        <button
          v-for="p in periods"
          :key="p.value"
          type="button"
          class="period-btn"
          :class="{ 'period-btn--active': period === p.value }"
          @click="period = p.value"
        >
          {{ p.label }}
        </button>
      </div>

      <WeightChart :entries="chartEntries" />

      <section class="entries-section" aria-labelledby="weight-entries-title">
        <h3 id="weight-entries-title" class="section-title">Mediciones registradas</h3>
        <p v-if="entries.length === 0" class="empty-text">
          Aún no hay mediciones. Registrá el primer peso para empezar a ver la evolución.
        </p>
        <div v-else class="entries-table-wrap">
          <table class="entries-table">
            <thead>
              <tr>
                <th>Fecha</th>
                <th>Peso</th>
                <th>Nota</th>
                <th aria-label="Acciones" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in [...entries].reverse()" :key="entry.id">
                <td>{{ formatDateOnly(entry.measured_at) }}</td>
                <td class="cell-strong">{{ formatWeight(entry.weight_grams) }}</td>
                <td>{{ entry.notes || '—' }}</td>
                <td class="cell-actions">
                  <button
                    type="button"
                    class="icon-btn"
                    :aria-label="`Editar medición del ${formatDateOnly(entry.measured_at)}`"
                    @click="openEdit(entry)"
                  >
                    <IconEdit :size="16" />
                  </button>
                  <button
                    type="button"
                    class="icon-btn icon-btn--danger"
                    :aria-label="`Eliminar medición del ${formatDateOnly(entry.measured_at)}`"
                    @click="entryToDelete = entry"
                  >
                    <IconTrash :size="16" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <WeightFormModal
      v-if="showForm"
      :pet-id="petId"
      :entry="entryToEdit"
      @close="showForm = false; entryToEdit = null"
    />

    <Teleport to="body">
      <div v-if="entryToDelete" class="modal-backdrop" @click.self="entryToDelete = null">
        <div class="confirm-modal" v-focus-trap aria-modal="true" role="dialog" aria-label="Eliminar medición">
          <h3>¿Eliminar esta medición?</h3>
          <p>
            Se eliminará el peso de {{ formatWeight(entryToDelete.weight_grams) }} del
            {{ formatDateOnly(entryToDelete.measured_at) }}. El peso actual se recalculará.
          </p>
          <div class="confirm-actions">
            <button type="button" class="btn-secondary" @click="entryToDelete = null">Cancelar</button>
            <button
              type="button"
              class="btn-danger"
              :disabled="deleteWeight.isPending.value"
              @click="confirmDelete"
            >
              Eliminar
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.weight-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.weight-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}
.weight-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.weight-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.btn-add {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  padding: var(--space-2) var(--space-4);
  cursor: pointer;
}
.stats-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: var(--space-3);
}
.stat-card {
  background: var(--color-bg-alt);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-3) var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.stat-label {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-weight: 500;
}
.stat-value {
  font-size: var(--text-lg);
  font-weight: 700;
  color: var(--color-text-primary);
}
.stat-value--up {
  color: var(--color-accent-dark);
}
.stat-value--down {
  color: var(--color-secondary);
}
.period-row {
  display: flex;
  gap: var(--space-2);
  flex-wrap: wrap;
}
.period-btn {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  border-radius: var(--radius-full);
  padding: var(--space-1) var(--space-3);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}
.period-btn--active {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-text-inverse);
}
.section-title {
  margin: 0 0 var(--space-2);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.entries-table-wrap {
  overflow-x: auto;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
}
.entries-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm);
}
.entries-table th,
.entries-table td {
  text-align: left;
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--color-border-light);
}
.entries-table tbody tr:last-child td {
  border-bottom: none;
}
.entries-table th {
  font-size: var(--text-xs);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
}
.cell-strong {
  font-weight: 600;
}
.cell-actions {
  white-space: nowrap;
  text-align: right !important;
}
.icon-btn {
  border: none;
  background: transparent;
  color: var(--color-text-tertiary);
  cursor: pointer;
  padding: var(--space-1);
  border-radius: var(--radius-sm);
}
.icon-btn:hover {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}
.icon-btn--danger:hover {
  color: var(--color-error);
}
.state-box {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
}
.state-box--error {
  color: var(--color-error);
}
.empty-text {
  margin: 0;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: var(--color-overlay);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}
.confirm-modal {
  background: var(--color-surface);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  padding: var(--space-6);
  max-width: 400px;
  width: 100%;
}
.confirm-modal h3 {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--text-lg);
}
.confirm-modal p {
  margin: 0 0 var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}
.btn-secondary,
.btn-danger {
  border-radius: var(--radius-md);
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-secondary {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-danger {
  border: none;
  background: var(--color-error);
  color: #fff;
}
</style>
