<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { IconChevronDown, IconFileText } from '@tabler/icons-vue'
import PetAvatar from '@/components/pets/PetAvatar.vue'
import CoverageStatusBadge from '@/components/reports/CoverageStatusBadge.vue'
import { getSpeciesLabel } from '@/constants/species'
import { getHealthCatalogCategoryLabel } from '@/constants/healthRecord'
import { PetCoverageStatus } from '@/constants/report'
import type { PetCoverage } from '@/types/report'
import { formatDateOnly } from '@/utils/date'
import { calculateCoveragePercent, formatFrequency } from '@/utils/report'

const props = defineProps<{
  coverage: PetCoverage
}>()

const expanded = shallowRef(false)

const percent = computed(() =>
  calculateCoveragePercent(
    props.coverage.up_to_date_count,
    props.coverage.total_required,
  ),
)

const progressTone = computed(() => {
  if (props.coverage.status === PetCoverageStatus.Overdue) return 'danger'
  if (props.coverage.status === PetCoverageStatus.Incomplete) return 'warn'
  return 'ok'
})

const speciesLabel = computed(() => getSpeciesLabel(props.coverage.species))

const hasItems = computed(() => props.coverage.total_required > 0)
</script>

<template>
  <article class="pet-coverage-card">
    <div class="pet-header">
      <PetAvatar :species="coverage.species" size="lg" />
      <div class="pet-identity">
        <h3 class="pet-name">{{ coverage.pet_name }}</h3>
        <p class="pet-meta">
          {{ speciesLabel }}<span v-if="coverage.breed"> · {{ coverage.breed }}</span>
        </p>
      </div>
      <CoverageStatusBadge :status="coverage.status" kind="pet" />
    </div>

    <div class="coverage-body">
      <template v-if="hasItems">
        <div class="progress-block">
          <div class="progress-header">
            <span class="progress-label">Cobertura</span>
            <span class="progress-value">{{ percent }}%</span>
          </div>
          <div
            class="progress-track"
            role="progressbar"
            :aria-valuenow="percent ?? 0"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-label="`Cobertura preventiva de ${coverage.pet_name}`"
          >
            <div
              class="progress-fill"
              :class="`progress-fill--${progressTone}`"
              :style="{ width: `${percent ?? 0}%` }"
            />
          </div>
        </div>

        <div class="counts">
          <span class="count count--ok">{{ coverage.up_to_date_count }} al día</span>
          <span class="count count--overdue">{{ coverage.overdue_count }} vencidos</span>
          <span class="count count--missing">{{ coverage.missing_count }} faltantes</span>
        </div>
      </template>
      <p v-else class="no-requirements">
        Sin esquema obligatorio definido para esta especie.
      </p>
    </div>

    <div class="card-actions">
      <button
        v-if="hasItems"
        type="button"
        class="btn-detail"
        :aria-expanded="expanded"
        @click="expanded = !expanded"
      >
        {{ expanded ? 'Ocultar detalle' : 'Ver detalle' }}
        <IconChevronDown
          :size="16"
          :stroke-width="2"
          class="chevron"
          :class="{ 'chevron--open': expanded }"
        />
      </button>
      <RouterLink :to="`/reports/pets/${coverage.pet_id}`" class="btn-report">
        <IconFileText :size="16" :stroke-width="2" />
        Ver informe
      </RouterLink>
      <RouterLink
        :to="{ name: 'report-pet-certificate', params: { petId: coverage.pet_id } }"
        class="btn-report"
      >
        Certificado
      </RouterLink>
    </div>

    <div v-if="expanded && hasItems" class="items-panel">
      <ul class="items-list">
        <li
          v-for="item in coverage.items"
          :key="item.health_catalog_id"
          class="item-row"
        >
          <div class="item-main">
            <span class="item-name">{{ item.name }}</span>
            <span class="item-category">
              {{ getHealthCatalogCategoryLabel(item.category) }} ·
              {{ formatFrequency(item.frequency_months) }}
            </span>
          </div>
          <div class="item-dates">
            <span>Última: {{ formatDateOnly(item.last_applied_date) }}</span>
            <span>Próxima: {{ formatDateOnly(item.next_due_date) }}</span>
          </div>
          <CoverageStatusBadge :status="item.status" />
        </li>
      </ul>
    </div>
  </article>
</template>

<style scoped>
.pet-coverage-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  box-shadow: var(--shadow-xs);
}

.pet-header {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.pet-identity {
  flex: 1;
  min-width: 0;
}

.pet-name {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.2;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pet-meta {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  margin-top: 2px;
}

.coverage-body {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: var(--space-1);
}

.progress-label {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.progress-value {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.progress-track {
  height: 6px;
  border-radius: var(--radius-full);
  background: var(--color-bg-alt);
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  border-radius: var(--radius-full);
  transition: width var(--transition-base);
}

.progress-fill--ok {
  background: var(--color-accent-muted);
}

.progress-fill--warn {
  background: #d99a2b;
}

.progress-fill--danger {
  background: var(--color-error);
}

.counts {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-2) var(--space-4);
}

.count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}

.count::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.count--ok::before {
  background: var(--color-accent-muted);
}

.count--overdue::before {
  background: var(--color-error);
}

.count--missing::before {
  background: #d99a2b;
}

.no-requirements {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.btn-detail {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  background: transparent;
  border: none;
  padding: var(--space-1) 0;
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
  transition: color var(--transition-fast);
}

.btn-detail:hover {
  color: var(--color-text-primary);
}

.btn-detail:focus-visible,
.btn-report:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

.chevron {
  transition: transform var(--transition-fast);
}

.chevron--open {
  transform: rotate(180deg);
}

.btn-report {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast), border-color var(--transition-fast);
}

.btn-report:hover {
  background: var(--color-bg-alt);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.items-panel {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-3);
}

.items-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.item-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  align-items: center;
  gap: var(--space-3);
}

.item-main {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.item-name {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.item-category {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.item-dates {
  display: flex;
  flex-direction: column;
  gap: 1px;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
  text-align: right;
  white-space: nowrap;
}

@media (max-width: 37.5em) {
  .item-row {
    grid-template-columns: minmax(0, 1fr);
    align-items: flex-start;
  }

  .item-dates {
    text-align: left;
    flex-direction: row;
    flex-wrap: wrap;
    gap: var(--space-3);
  }
}
</style>
