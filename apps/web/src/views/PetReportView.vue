<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { IconAlertCircle, IconArrowLeft, IconPrinter } from '@tabler/icons-vue'
import PetReportDocument from '@/components/reports/PetReportDocument.vue'
import { usePetHealthReport } from '@/composables/useReports'

const route = useRoute()

const petId = computed(() => {
  const param = route.params.petId
  if (Array.isArray(param)) return param[0] ?? ''
  return param ?? ''
})

const { report, isLoading, isError, error, refresh } = usePetHealthReport(petId)

const openedFromPet = computed(() => route.query.from === 'pet')

const backTarget = computed(() =>
  openedFromPet.value ? `/pets/${petId.value}/vaccines` : '/reports',
)

const backLabel = computed(() =>
  openedFromPet.value ? 'Volver a la mascota' : 'Volver a reportes',
)

const errorMessage = computed(() =>
  error.value instanceof Error ? error.value.message : 'No se pudo cargar el informe',
)

function printReport() {
  window.print()
}
</script>

<template>
  <div class="report-page">
    <div class="report-toolbar no-print">
      <RouterLink :to="backTarget" class="btn-back">
        <IconArrowLeft :size="16" :stroke-width="2" />
        {{ backLabel }}
      </RouterLink>
      <div class="toolbar-actions">
        <RouterLink
          :to="{ name: 'report-pet-certificate', params: { petId } }"
          class="btn-secondary"
        >
          Certificado de vacunación
        </RouterLink>
        <button
          type="button"
          class="btn-print"
          :disabled="!report"
          @click="printReport"
        >
          <IconPrinter :size="16" :stroke-width="2" />
          Imprimir / Guardar PDF
        </button>
      </div>
    </div>

    <div v-if="isLoading" class="state-card no-print" role="status">
      <div class="spinner" />
      <p>Cargando informe de salud…</p>
    </div>

    <div v-else-if="isError" class="state-card state-card--error no-print" role="alert">
      <IconAlertCircle :size="36" :stroke-width="1.5" />
      <p>{{ errorMessage }}</p>
      <div class="state-actions">
        <button type="button" class="btn-secondary" @click="refresh()">
          Reintentar
        </button>
        <RouterLink :to="backTarget" class="btn-back">{{ backLabel }}</RouterLink>
      </div>
    </div>

    <PetReportDocument v-else-if="report" :report="report" />
  </div>
</template>

<style scoped>
.report-page {
  min-height: 100vh;
  background: var(--color-bg-alt);
  padding: var(--space-6) clamp(var(--space-4), 4vw, var(--space-8));
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}

.report-toolbar {
  max-width: 860px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.btn-back {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-md);
  transition: background var(--transition-fast), color var(--transition-fast);
}

.btn-back:hover {
  background: var(--color-surface);
  color: var(--color-text-primary);
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-wrap: wrap;
}

.btn-back:focus-visible,
.btn-print:focus-visible,
.btn-secondary:focus-visible {
  outline: 2px solid var(--color-accent);
  outline-offset: 2px;
}

.btn-print {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  transition: background var(--transition-fast);
}

.btn-print:hover:not(:disabled) {
  background: var(--color-accent-hover);
}

.btn-print:disabled {
  opacity: 0.5;
  cursor: default;
}

.state-card {
  max-width: 860px;
  width: 100%;
  margin: 0 auto;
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

.state-actions {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex-wrap: wrap;
  justify-content: center;
}

.btn-secondary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: var(--space-2) var(--space-5);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: 600;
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

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media print {
  @page {
    size: A4;
    margin: 14mm;
  }

  .report-page {
    background: #fff;
    padding: 0;
    min-height: 0;
  }

  .no-print {
    display: none !important;
  }
}
</style>
