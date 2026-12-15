<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { IconClock } from '@tabler/icons-vue'
import { useUpcomingAppointments } from '@/composables/useAppointments'
import { useGetPets } from '@/composables/usePets'
import { formatAppointmentDateTime } from '@/constants/appointment'

const { data: appointmentsData, isLoading, isError } = useUpcomingAppointments(5)
const { data: petsData } = useGetPets()

const appointments = computed(() => appointmentsData.value ?? [])
const petNames = computed(() => {
  const map = new Map<string, string>()
  for (const pet of petsData.value ?? []) map.set(pet.id, pet.name)
  return map
})
</script>

<template>
  <section class="panel">
    <div class="panel-header">
      <h2 class="panel-title">
        <IconClock :size="18" :stroke-width="1.75" />
        Próximas citas
      </h2>
      <RouterLink to="/appointments" class="link">Ver todas</RouterLink>
    </div>
    <p v-if="isLoading" class="panel-state">Cargando citas…</p>
    <p v-else-if="isError" class="panel-state panel-state--error">No se pudieron cargar las citas.</p>
    <p v-else-if="appointments.length === 0" class="panel-state">No hay citas próximas.</p>
    <ul v-else class="appt-list">
      <li v-for="appt in appointments" :key="appt.id" class="appt-row">
        <div>
          <p class="appt-title">{{ appt.title }} · {{ petNames.get(appt.pet_id) ?? 'Mascota' }}</p>
          <p class="appt-meta">
            {{ formatAppointmentDateTime(appt.starts_at) }}
            <template v-if="appt.clinic"> · {{ appt.clinic }}</template>
          </p>
        </div>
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
  gap: var(--space-3);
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
.link {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-accent);
  text-decoration: none;
}
.panel-state {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.panel-state--error {
  color: var(--color-error);
}
.appt-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.appt-row {
  padding-bottom: var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
}
.appt-row:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.appt-title {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.appt-meta {
  margin: 2px 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
</style>
