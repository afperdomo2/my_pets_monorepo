<script setup lang="ts">
import { computed, ref } from 'vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import { IconActivity, IconRefresh } from '@tabler/icons-vue'
import { useActivityFeed } from '@/composables/useActivity'
import { useGetPets } from '@/composables/usePets'
import { PER_PAGE_DEFAULT } from '@/constants/pagination'

const page = ref(1)
const perPage = ref(PER_PAGE_DEFAULT)
const type = ref('')
const petId = ref('')

const { data: pets } = useGetPets()
const { items, total, totalPages, isLoading, isError, isFetching, refetch } = useActivityFeed({
  page,
  perPage,
  type,
  petId,
})

const typeOptions = [
  { value: '', label: 'Todos los tipos' },
  { value: 'pet', label: 'Mascotas' },
  { value: 'weight', label: 'Peso' },
  { value: 'health_record', label: 'Vacunas / desparasitación' },
  { value: 'vaccine_application', label: 'Dosis aplicadas' },
  { value: 'exam', label: 'Exámenes' },
  { value: 'medication_log', label: 'Medicamentos' },
  { value: 'care_log', label: 'Rutina diaria' },
  { value: 'expense', label: 'Gastos' },
  { value: 'appointment', label: 'Citas' },
]

const typeIcons: Record<string, string> = {
  pet: '🐾', weight: '⚖️', health_record: '💉', vaccine_application: '💉',
  exam: '🩺', medication_log: '💊', care_log: '✅', expense: '💵', appointment: '📅',
}

const hasFilters = computed(() => type.value !== '' || petId.value !== '')

function resetFilters() {
  type.value = ''
  petId.value = ''
  page.value = 1
}

function applyFilters() {
  page.value = 1
}

function formatDateTime(value: string): string {
  return new Date(value).toLocaleString('es-ES', {
    day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit',
  })
}
</script>

<template>
  <div class="activity-view">
    <header class="page-header">
      <div>
        <h1 class="page-title">
          <IconActivity :size="22" :stroke-width="1.75" />
          Actividad
        </h1>
        <p class="page-subtitle">Historial cronológico de lo que pasó con tus mascotas</p>
      </div>
      <button type="button" class="btn-refresh" :disabled="isFetching" @click="refetch()">
        <IconRefresh :size="16" :class="{ spinning: isFetching }" />
        Actualizar
      </button>
    </header>

    <div class="filters">
      <label class="filter-field">
        <span>Tipo</span>
        <select v-model="type" class="filter-input" @change="applyFilters">
          <option v-for="opt in typeOptions" :key="opt.value" :value="opt.value">
            {{ opt.label }}
          </option>
        </select>
      </label>
      <label class="filter-field">
        <span>Mascota</span>
        <select v-model="petId" class="filter-input" @change="applyFilters">
          <option value="">Todas</option>
          <option v-for="pet in pets" :key="pet.id" :value="pet.id">{{ pet.name }}</option>
        </select>
      </label>
      <button v-if="hasFilters" type="button" class="btn-clear" @click="resetFilters">
        Limpiar filtros
      </button>
    </div>

    <div v-if="isLoading" class="state-card" role="status">Cargando actividad…</div>
    <div v-else-if="isError" class="state-card state-card--error" role="alert">
      No se pudo cargar la actividad.
    </div>
    <div v-else-if="items.length === 0" class="state-card">
      No hay actividad para los filtros seleccionados.
    </div>

    <template v-else>
      <ul class="activity-list">
        <li v-for="item in items" :key="item.id" class="activity-row">
          <span class="activity-icon" aria-hidden="true">{{ typeIcons[item.type] ?? '🐾' }}</span>
          <div class="activity-body">
            <p class="activity-title">{{ item.title }}</p>
            <p v-if="item.description" class="activity-desc">{{ item.description }}</p>
          </div>
          <time class="activity-time" :datetime="item.occurred_at">{{ formatDateTime(item.occurred_at) }}</time>
        </li>
      </ul>

      <footer class="activity-footer">
        <span class="total">{{ total }} eventos</span>
        <AppPagination
          :current-page="page"
          :total-pages="totalPages"
          :total-items="total"
          :per-page="perPage"
          @update:page="page = $event"
        />
      </footer>
    </template>
  </div>
</template>

<style scoped>
.activity-view {
  width: 100%;
  padding: var(--space-8) var(--space-10);
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
}
.page-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0 0 var(--space-1);
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 700;
  color: var(--color-text-primary);
}
.page-subtitle {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.btn-refresh {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
  font-weight: 500;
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
.filters {
  display: flex;
  align-items: flex-end;
  gap: var(--space-3);
  flex-wrap: wrap;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
}
.filter-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  flex: 1 1 180px;
  min-width: 0;
}
.filter-input {
  width: 100%;
  padding: var(--space-2) var(--space-3);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-clear {
  border: none;
  background: transparent;
  color: var(--color-accent);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
  padding: var(--space-2) 0;
}
.state-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-10) var(--space-5);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}
.state-card--error {
  color: var(--color-error);
}
.activity-list {
  list-style: none;
  margin: 0;
  padding: 0;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  overflow: hidden;
}
.activity-row {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-light);
}
.activity-row:last-child {
  border-bottom: none;
}
.activity-icon {
  font-size: 1.2rem;
  line-height: 1.4;
  flex-shrink: 0;
}
.activity-body {
  flex: 1;
  min-width: 0;
}
.activity-title {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.45;
}
.activity-desc {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.activity-time {
  flex-shrink: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  white-space: nowrap;
}
.activity-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}
.total {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
@media (max-width: 768px) {
  .activity-view {
    padding: var(--space-5) var(--space-4);
    gap: var(--space-4);
  }
  .activity-row {
    flex-wrap: wrap;
    padding: var(--space-4);
  }
  .activity-time {
    white-space: normal;
    flex-basis: 100%;
    padding-left: calc(1.2rem + var(--space-3));
  }
}
</style>
