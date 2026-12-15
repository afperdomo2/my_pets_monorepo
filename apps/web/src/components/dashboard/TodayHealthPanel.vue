<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { IconStethoscope } from '@tabler/icons-vue'
import DashboardPanel from '@/components/dashboard/DashboardPanel.vue'
import { useGetUpcomingRecordsPaged } from '@/composables/useHealthRecords'
import { formatDateOnly } from '@/utils/date'

const { records, isLoading, isError } = useGetUpcomingRecordsPaged(5)

function routeFor(petId: string, category: string) {
  if (category === 'vaccine') return { name: 'pet-detail-vaccines', params: { id: petId } }
  if (category === 'deworming') return { name: 'pet-detail-deworming', params: { id: petId } }
  return { name: 'pet-detail-exams', params: { id: petId } }
}
</script>

<template>
  <DashboardPanel title="Próximos eventos de salud" :icon="IconStethoscope">
    <p v-if="isLoading" class="dash-state">Cargando eventos…</p>
    <p v-else-if="isError" class="dash-state dash-state--error">
      No se pudieron cargar los eventos.
    </p>
    <p v-else-if="records.length === 0" class="dash-state">
      No hay eventos de salud pendientes.
    </p>
    <ul v-else class="event-list">
      <li v-for="record in records" :key="record.id">
        <RouterLink :to="routeFor(record.pet_id, record.category)" class="event-row">
          <span class="event-name">{{ record.name }} · {{ record.pet.name }}</span>
          <span class="event-date">{{ formatDateOnly(record.next_dose_date) }}</span>
        </RouterLink>
      </li>
    </ul>
  </DashboardPanel>
</template>

<style scoped>
.dash-state {
  margin: 0;
  padding: var(--space-2) 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.dash-state--error {
  color: var(--color-danger);
}

.event-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.event-row {
  display: flex;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--color-border-light);
  color: var(--color-text-primary);
  text-decoration: none;
  font-size: var(--text-sm);
}

.event-list li:first-child .event-row {
  padding-top: 0;
}

.event-list li:last-child .event-row {
  border-bottom: none;
  padding-bottom: 0;
}

.event-row:hover .event-name {
  color: var(--color-accent-dark);
}

.event-name {
  font-weight: 600;
}

.event-date {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
</style>
