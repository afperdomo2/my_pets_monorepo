<script setup lang="ts">
import { computed } from 'vue'
import TodayCarePanel from '@/components/dashboard/TodayCarePanel.vue'
import TodayMedicationsPanel from '@/components/dashboard/TodayMedicationsPanel.vue'
import TodayHealthPanel from '@/components/dashboard/TodayHealthPanel.vue'
import TodayAppointmentsPanel from '@/components/dashboard/TodayAppointmentsPanel.vue'

const todayLabel = computed(() =>
  new Date().toLocaleDateString('es-ES', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }),
)
</script>

<template>
  <div class="today-view">
    <header class="page-header">
      <h1 class="page-title">Hoy</h1>
      <p class="page-subtitle">{{ todayLabel }}</p>
    </header>

    <div class="today-grid">
      <TodayCarePanel />
      <TodayMedicationsPanel />
      <TodayHealthPanel />
      <TodayAppointmentsPanel />
    </div>
  </div>
</template>

<style scoped>
.today-view {
  width: 100%;
  padding: var(--space-8) var(--space-10);
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
}
.page-header {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
}
.page-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 700;
  color: var(--color-text-primary);
}
.page-subtitle {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  text-transform: capitalize;
}
.today-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-5);
  align-items: start;
}

@media (max-width: 1024px) {
  .today-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .today-view {
    padding: var(--space-5) var(--space-4);
    gap: var(--space-4);
  }
  .today-grid {
    gap: var(--space-4);
  }
}
</style>
