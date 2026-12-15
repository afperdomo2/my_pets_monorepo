<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { IconAlertCircle, IconArrowLeft, IconPrinter } from '@tabler/icons-vue'
import PetEmergencyCard from '@/components/reports/PetEmergencyCard.vue'
import { useGetPet } from '@/composables/usePets'
import { useMedications } from '@/composables/useMedications'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const authStore = useAuthStore()

const petId = computed(() => {
  const param = route.params.id
  if (Array.isArray(param)) return param[0] ?? ''
  return param ?? ''
})

const { data: pet, isLoading, isError, error, refetch } = useGetPet(petId.value)
const { data: medsData } = useMedications(petId)
const medications = computed(() => medsData.value ?? [])

const errorMessage = computed(() =>
  error.value instanceof Error ? error.value.message : 'No se pudo cargar la mascota',
)

function printCard() {
  window.print()
}
</script>

<template>
  <div class="emergency-page">
    <div class="report-toolbar no-print">
      <RouterLink :to="{ name: 'pet-detail-vaccines', params: { id: petId } }" class="btn-back">
        <IconArrowLeft :size="16" :stroke-width="2" />
        Volver a la mascota
      </RouterLink>
      <button type="button" class="btn-print" :disabled="!pet" @click="printCard">
        <IconPrinter :size="16" :stroke-width="2" />
        Imprimir / Guardar PDF
      </button>
    </div>

    <div v-if="isLoading" class="state-card no-print" role="status">Cargando ficha…</div>
    <div v-else-if="isError || !pet" class="state-card state-card--error no-print" role="alert">
      <IconAlertCircle :size="36" :stroke-width="1.5" />
      <p>{{ errorMessage }}</p>
      <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
    </div>

    <PetEmergencyCard
      v-else
      :pet="pet"
      :medications="medications"
      :owner-name="authStore.user?.name"
    />
  </div>
</template>

<style scoped>
.emergency-page {
  min-height: 100vh;
  background: var(--color-bg-alt);
  padding: var(--space-6) clamp(var(--space-4), 4vw, var(--space-8));
  display: flex;
  flex-direction: column;
  gap: var(--space-5);
}
.report-toolbar {
  max-width: 820px;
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
  text-decoration: none;
}
.btn-back:hover {
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-print {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-print:disabled {
  opacity: 0.5;
  cursor: default;
}
.state-card {
  max-width: 820px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  align-items: center;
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
}
.btn-secondary {
  padding: var(--space-2) var(--space-5);
  border-radius: var(--radius-md);
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
@media print {
  @page {
    size: A4;
    margin: 14mm;
  }
  .emergency-page {
    background: #fff;
    padding: 0;
    min-height: 0;
  }
  .no-print {
    display: none !important;
  }
}
</style>
