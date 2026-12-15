<script setup lang="ts">
import { computed } from 'vue'
import { IconAlertCircle, IconChartBar, IconPaw, IconRefresh } from '@tabler/icons-vue'
import CoverageSummaryCards from '@/components/reports/CoverageSummaryCards.vue'
import PetCoverageCard from '@/components/reports/PetCoverageCard.vue'
import { usePreventiveCoverage } from '@/composables/useReports'

const {
  summary,
  pets,
  isLoading,
  isFetching,
  isError,
  error,
  refresh,
} = usePreventiveCoverage()

const errorMessage = computed(() =>
  error.value instanceof Error ? error.value.message : 'Error al cargar los reportes',
)
</script>

<template>
  <div class="reports-view">
    <header class="page-header">
      <div class="page-header-text">
        <h1 class="page-title">Reportes</h1>
        <p class="page-subtitle">Cobertura preventiva y salud de tus mascotas</p>
      </div>
      <button
        type="button"
        class="btn-refresh"
        :disabled="isFetching"
        @click="refresh()"
      >
        <IconRefresh
          :size="16"
          :stroke-width="2"
          :class="{ spinning: isFetching }"
        />
        <span>Actualizar</span>
      </button>
    </header>

    <div v-if="isLoading" class="state-card" role="status">
      <div class="spinner" />
      <p>Cargando reportes…</p>
    </div>

    <div v-else-if="isError" class="state-card state-card--error" role="alert">
      <IconAlertCircle :size="36" :stroke-width="1.5" />
      <p>{{ errorMessage }}</p>
      <button type="button" class="btn-secondary" @click="refresh()">
        Reintentar
      </button>
    </div>

    <div v-else-if="pets.length === 0" class="state-card state-card--empty">
      <div class="empty-icon">
        <IconPaw :size="28" :stroke-width="1.5" />
      </div>
      <h2 class="empty-title">Aún no tienes mascotas registradas</h2>
      <p class="empty-text">
        Agrega tu primera mascota para ver su cobertura preventiva y generar informes de salud.
      </p>
      <RouterLink to="/pets" class="btn-primary">Agregar mascota</RouterLink>
    </div>

    <template v-else>
      <CoverageSummaryCards v-if="summary" :summary="summary" />

      <section class="coverage-section" aria-labelledby="coverage-section-title">
        <div class="section-header">
          <div>
            <h2 id="coverage-section-title" class="section-title">
              Cobertura por mascota
            </h2>
            <p class="section-subtitle">
              Estado del esquema obligatorio de vacunas y desparasitaciones
            </p>
          </div>
          <span class="section-count">
            <IconChartBar :size="16" :stroke-width="2" />
            {{ pets.length }} {{ pets.length === 1 ? 'mascota' : 'mascotas' }}
          </span>
        </div>

        <div class="coverage-grid">
          <PetCoverageCard
            v-for="pet in pets"
            :key="pet.pet_id"
            :coverage="pet"
          />
        </div>
      </section>

      <p class="coverage-note">
        La cobertura se calcula con los ítems obligatorios de la Guía de salud
        registrados en el historial de cada mascota.
      </p>
    </template>
  </div>
</template>

<style scoped>
.reports-view {
  width: 100%;
  padding: var(--space-8) clamp(var(--space-4), 5vw, var(--space-10));
  display: flex;
  flex-direction: column;
  gap: clamp(var(--space-5), 4vw, var(--space-8));
}

.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
}

.page-title {
  font-size: clamp(var(--text-xl), 4vw, var(--text-2xl));
  font-weight: 700;
  color: var(--color-text-primary);
  margin: 0 0 var(--space-1);
  line-height: 1.2;
}

.page-subtitle {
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
  transition: background var(--transition-fast), color var(--transition-fast);
}

.btn-refresh:hover:not(:disabled) {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

.btn-refresh:focus-visible,
.btn-primary:focus-visible,
.btn-secondary:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

.btn-refresh:disabled {
  opacity: 0.6;
  cursor: default;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.state-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-3);
  text-align: center;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-12) var(--space-6);
  color: var(--color-text-secondary);
  font-size: var(--text-sm);
}

.state-card--error {
  color: var(--color-error);
  border-color: var(--color-error-border);
  background: var(--color-error-light);
}

.state-card--empty {
  gap: var(--space-3);
}

.empty-icon {
  width: 56px;
  height: 56px;
  border-radius: var(--radius-full);
  background: var(--color-accent-light);
  color: var(--color-accent);
  display: flex;
  align-items: center;
  justify-content: center;
}

.empty-title {
  font-size: var(--text-lg);
  color: var(--color-text-primary);
}

.empty-text {
  max-width: 420px;
  color: var(--color-text-secondary);
  line-height: 1.6;
}

.btn-primary,
.btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-5);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast);
}

.btn-primary {
  background: var(--color-accent);
  color: var(--color-text-inverse);
}

.btn-primary:hover {
  background: var(--color-accent-hover);
  color: var(--color-text-inverse);
}

.btn-secondary {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
}

.btn-secondary:hover {
  background: var(--color-bg-alt);
}

.spinner {
  width: 28px;
  height: 28px;
  border: 3px solid var(--color-border);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

.coverage-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.section-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
}

.section-title {
  font-family: var(--font-display);
  font-size: var(--text-xl);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.2;
}

.section-subtitle {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  margin-top: var(--space-1);
}

.section-count {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
}

.coverage-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
  gap: var(--space-4);
}

.coverage-note {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  line-height: 1.5;
}
</style>
