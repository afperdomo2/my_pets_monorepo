<script setup lang="ts">
import ViewVaccineApplicationsModal from '@/components/health-tabs/ViewVaccineApplicationsModal.vue'
import { IconVaccine } from '@tabler/icons-vue'
import { ref, computed } from 'vue'
import { useGetAllHealthRecords } from '@/composables/useHealthRecords'
import { getSpeciesLabel } from '@/constants/species'
import PetAvatar from '@/components/pets/PetAvatar.vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import PerPageSelector from '@/components/ui/PerPageSelector.vue'

const page = ref(1)
const perPage = ref(10)

const { data, isLoading, isError, refresh } = useGetAllHealthRecords(page, perPage)

const records = computed(() => data.value?.data ?? [])
const total = computed(() => data.value?.total ?? 0)
const totalPages = computed(() => data.value?.total_pages ?? 0)

function formatDate(dateStr: string | null): string {
  if (!dateStr) return '—'
  const date = new Date(dateStr)
  return date.toLocaleDateString('es-ES', { day: '2-digit', month: 'short', year: 'numeric' })
}

function formatDosesText(record: (typeof records.value)[number]): string {
  if (record.total_doses === 1) return 'Única'
  const applied = record.applied_doses_count ?? 0
  if (record.total_doses) {
    return `${applied} de ${record.total_doses}`
  }
  return String(applied)
}

const showApplicationsModal = ref(false)
const applicationsModalRecordId = ref<string | null>(null)

function openApplicationsModal(healthRecordId: string) {
  applicationsModalRecordId.value = healthRecordId
  showApplicationsModal.value = true
}

function closeApplicationsModal() {
  showApplicationsModal.value = false
  applicationsModalRecordId.value = null
}
</script>

<template>
  <div class="history-panel">
    <div class="panel-header">
      <h2>Historial de vacunación</h2>
      <span class="panel-count">{{ total }} registros</span>
    </div>

    <div class="table-wrapper">
      <table v-if="!isLoading && !isError" class="history-table">
          <thead>
            <tr>
              <th>Mascota</th>
              <th>Vacuna</th>
              <th class="th-center"># Dosis</th>
              <th class="th-center">Fecha aplicación</th>
              <th class="th-center">Próxima dosis</th>
              <th class="th-center">Dosis</th>
            </tr>
          </thead>
        <tbody>
          <tr v-for="record in records" :key="record.id" class="history-row">
            <td>
              <div class="pet-cell">
                <PetAvatar :species="record.pet.species" :name="record.pet.name" size="sm" />
                <div class="pet-cell-info">
                  <router-link
                    :to="{ name: 'pet-detail-vaccines', params: { id: record.pet_id } }"
                    class="pet-cell-link"
                  >
                    {{ record.pet.name }}
                  </router-link>
                  <span class="pet-cell-species">{{ getSpeciesLabel(record.pet.species) }}</span>
                </div>
              </div>
            </td>
            <td>
              <div class="vaccine-cell">
                <span class="vaccine-name">{{ record.name }}</span>
                <span
                  v-if="record.notes"
                  class="vaccine-note"
                  :title="record.notes"
                >{{ record.notes }}</span>
              </div>
            </td>
            <td class="td-center">
              <span class="doses-count">{{ formatDosesText(record) }}</span>
            </td>
            <td class="td-center">
              <span class="date-cell">{{ formatDate(record.application_date) }}</span>
            </td>
            <td class="td-center">
              <span class="date-cell">{{ formatDate(record.next_dose_date) }}</span>
            </td>
            <td class="td-center">
              <button
                class="btn-doses"
                title="Ver aplicaciones"
                @click="openApplicationsModal(record.id)"
              >
                <IconVaccine :size="14" :stroke-width="2" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-else-if="isLoading" class="loading-state">
        <div class="spinner" />
        <p>Cargando registros...</p>
      </div>

      <div v-else-if="isError" class="error-state">
        <p>Error al cargar los registros</p>
        <button class="btn-retry" @click="refresh">Reintentar</button>
      </div>
    </div>

    <!-- Vista card para móvil (container < 560px) -->
    <div v-if="!isLoading && !isError" class="record-cards">
      <div v-for="record in records" :key="`card-${record.id}`" class="record-card">
        <div class="record-card__top">
          <PetAvatar :species="record.pet.species" :name="record.pet.name" size="sm" />
          <span class="record-card__vaccine">{{ record.pet.name }} — {{ record.name }}</span>
          <button
            class="btn-doses-card"
            title="Ver aplicaciones"
            @click="openApplicationsModal(record.id)"
          >
            <IconVaccine :size="14" :stroke-width="2" />
          </button>
        </div>
        <div class="record-card__doses">
          <span class="record-card__doses-label"># Dosis</span>
          <span class="record-card__doses-value">{{ formatDosesText(record) }}</span>
        </div>
        <div class="record-card__dates">
          <div class="record-card__date-item">
            <span class="record-card__date-label">Aplicada</span>
            <span class="record-card__date-value">{{ formatDate(record.application_date) }}</span>
          </div>
          <div class="record-card__date-item">
            <span class="record-card__date-label">Próxima</span>
            <span class="record-card__date-value">{{ formatDate(record.next_dose_date) }}</span>
          </div>
        </div>
        <p v-if="record.notes" class="record-card__note" :title="record.notes">
          {{ record.notes }}
        </p>
      </div>
    </div>

    <!-- Paginación -->
    <div class="table-footer">
      <PerPageSelector v-model="perPage" :options="[10, 25, 50]" />
      <AppPagination
        :current-page="page"
        :total-pages="totalPages"
        :total-items="total"
        :per-page="perPage"
        @update:page="page = $event"
      />
    </div>

    <!-- Modal ver aplicaciones -->
    <ViewVaccineApplicationsModal
      v-if="showApplicationsModal && applicationsModalRecordId"
      :health-record-id="applicationsModalRecordId"
      category="vaccine"
      @close="closeApplicationsModal"
    />
  </div>
</template>

<style scoped>
/* ── Panel ────────────────────────── */
.history-panel {
  container-type: inline-size;
  container-name: history-panel;

  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  flex-wrap: wrap;
  padding: var(--space-5) var(--space-6);
  border-bottom: 1px solid var(--color-border-light);
}

.panel-header h2 {
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}

.panel-count {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-weight: 500;
}

.doses-count {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.btn-doses {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  background: #e0f2fe;
  color: #0284c7;
  border: 1.5px solid #bae6fd;
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast), border-color var(--transition-fast);
}

.btn-doses:hover {
  background: #bae6fd;
  color: #0369a1;
  border-color: #0284c7;
}

/* ── Tabla (desktop: ≥ 560px del contenedor) ────────── */
.table-wrapper {
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
}

.history-table {
  width: 100%;
  min-width: 560px;
  border-collapse: collapse;
}

.history-table thead tr {
  background: var(--color-bg);
  border-bottom: 1px solid var(--color-border-light);
}

.history-table th {
  padding: var(--space-3) var(--space-4);
  text-align: left;
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.history-table th.th-center {
  text-align: center;
}

.history-row {
  transition: background var(--transition-fast);
}

.history-row:hover {
  background: var(--color-bg-alt);
}

.history-row td {
  padding: var(--space-3) var(--space-4);
  border-bottom: 1px solid var(--color-border-light);
}

.history-row:last-child td {
  border-bottom: none;
}

.td-center {
  text-align: center;
}

/* ── Celdas ──────────────────────── */
.pet-cell {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.pet-cell-info {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.pet-cell-link {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-accent);
  text-decoration: none;
  transition: color var(--transition-fast);
}

.pet-cell-link:hover {
  color: var(--color-accent-dark);
  text-decoration: underline;
}

.pet-cell-species {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.vaccine-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.vaccine-name {
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  font-weight: 500;
}

.vaccine-note {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  line-height: 1.4;
}

.date-cell {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  white-space: nowrap;
}

/* ── Badges de estado ────────────── */
.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px var(--space-3);
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  white-space: nowrap;
}

.status--uptodate {
  background: var(--color-success-soft);
  color: var(--color-success);
}

.status--upcoming {
  background: var(--color-secondary-light);
  color: var(--color-secondary);
}

.status--overdue {
  background: var(--color-error-light);
  color: var(--color-error);
}

/* ── Vista card para contenedores pequeños (< 560px) ─── */
/* Ocultar tabla, mostrar cards */
.record-cards {
  display: none;
}

@container history-panel (max-width: 559px) {
  .table-wrapper {
    display: none;
  }

  .record-cards {
    display: flex;
    flex-direction: column;
    gap: 0;
  }

  .record-card {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: var(--space-2) var(--space-3);
    padding: var(--space-4);
    border-bottom: 1px solid var(--color-border-light);
  }

  .record-card:last-child {
    border-bottom: none;
  }

  .record-card__top {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    grid-column: 1 / -1;
  }

  .record-card__vaccine {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--color-text-primary);
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .btn-doses-card {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    background: #e0f2fe;
    color: #0284c7;
    border: 1.5px solid #bae6fd;
    border-radius: var(--radius-md);
    cursor: pointer;
    flex-shrink: 0;
  }

  .btn-doses-card:hover {
    background: #bae6fd;
    color: #0369a1;
    border-color: #0284c7;
  }

  .record-card__doses {
    margin-top: var(--space-2);
    padding-top: var(--space-2);
    border-top: 1px solid var(--color-border-light);
    display: flex;
    flex-direction: column;
    gap: 4px;
    grid-column: 1 / -1;
  }

  .record-card__doses-label {
    font-size: 0.65rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--color-text-tertiary);
  }

  .record-card__doses-value {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--color-text-primary);
  }

  .record-card__dates {
    display: flex;
    gap: var(--space-4);
    grid-column: 1;
  }

  .record-card__date-item {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .record-card__date-label {
    font-size: 0.65rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--color-text-tertiary);
  }

  .record-card__date-value {
    font-size: var(--text-xs);
    color: var(--color-text-secondary);
  }

  .record-card__note {
    font-size: var(--text-xs);
    color: var(--color-text-tertiary);
    margin: 0;
    line-height: 1.4;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    grid-column: 1;
  }

  .record-card__status {
    grid-column: 2;
    grid-row: 2;
    display: flex;
    align-items: flex-end;
    justify-content: flex-end;
  }
}

/* ── Estados de carga/error ──────── */
.loading-state,
.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--space-10) var(--space-4);
  gap: var(--space-3);
}

.loading-state p,
.error-state p {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.spinner {
  width: 32px;
  height: 32px;
  border: 3px solid var(--color-border);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.btn-retry {
  padding: var(--space-2) var(--space-4);
  min-height: 44px;
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
  transition: background var(--transition-fast);
}

.btn-retry:hover {
  background: var(--color-accent-hover);
}

/* ── Footer con paginación ───────── */
.table-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
  padding: var(--space-4) var(--space-6);
  border-top: 1px solid var(--color-border-light);
  background: var(--color-bg);
}

@container history-panel (max-width: 480px) {
  .panel-header {
    padding: var(--space-4);
  }

  .table-footer {
    flex-direction: column;
    align-items: stretch;
    padding: var(--space-3) var(--space-4);
    gap: var(--space-3);
  }
}
</style>
