<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { IconStethoscope } from '@tabler/icons-vue'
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
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconStethoscope :size="18" :stroke-width="1.75" />
        Próximos eventos de salud
      </h2>
    </div>
    <p v-if="isLoading" class="panel-state">Cargando eventos…</p>
    <p v-else-if="isError" class="panel-state panel-state--error">No se pudieron cargar los eventos.</p>
    <p v-else-if="records.length === 0" class="panel-state">No hay eventos de salud pendientes.</p>
    <ul v-else class="event-list">
      <li v-for="record in records" :key="record.id">
        <RouterLink :to="routeFor(record.pet_id, record.category)" class="event-row">
          <span class="event-name">{{ record.name }} · {{ record.pet.name }}</span>
          <span class="event-date">{{ formatDateOnly(record.next_dose_date) }}</span>
        </RouterLink>
      </li>
    </ul>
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
.panel-state {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.panel-state--error {
  color: var(--color-error);
}
.event-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.event-row {
  display: flex;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
  padding: var(--space-2) 0;
  border-bottom: 1px solid var(--color-border-light);
  color: var(--color-text-primary);
  text-decoration: none;
  font-size: var(--text-sm);
}
.event-list li:last-child .event-row {
  border-bottom: none;
}
.event-row:hover .event-name {
  color: var(--color-accent);
}
.event-name {
  font-weight: 600;
}
.event-date {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
</style>
