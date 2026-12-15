<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { IconClock } from '@tabler/icons-vue'
import DashboardPanel from '@/components/dashboard/DashboardPanel.vue'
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
  <DashboardPanel title="Próximas citas" :icon="IconClock">
    <template #actions>
      <RouterLink to="/appointments" class="panel-link">Ver todas</RouterLink>
    </template>

    <p v-if="isLoading" class="dash-state">Cargando citas…</p>
    <p v-else-if="isError" class="dash-state dash-state--error">
      No se pudieron cargar las citas.
    </p>
    <p v-else-if="appointments.length === 0" class="dash-state">No hay citas próximas.</p>
    <ul v-else class="appt-list">
      <li v-for="appt in appointments" :key="appt.id" class="appt-row">
        <p class="appt-title">{{ appt.title }} · {{ petNames.get(appt.pet_id) ?? 'Mascota' }}</p>
        <p class="appt-meta">
          {{ formatAppointmentDateTime(appt.starts_at) }}
          <template v-if="appt.clinic"> · {{ appt.clinic }}</template>
        </p>
      </li>
    </ul>
  </DashboardPanel>
</template>

<style scoped>
.panel-link {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-accent);
  text-decoration: none;
  padding: var(--space-1) var(--space-2);
  border-radius: var(--radius-md);
}

.panel-link:hover {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}

.dash-state {
  margin: 0;
  padding: var(--space-2) 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.dash-state--error {
  color: var(--color-danger);
}

.appt-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.appt-row {
  padding: var(--space-3) 0;
  border-bottom: 1px solid var(--color-border-light);
}

.appt-row:first-child {
  padding-top: 0;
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
