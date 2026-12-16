<script setup lang="ts">
import { computed } from 'vue'
import { IconAlertTriangle, IconHeartbeat, IconNotes } from '@tabler/icons-vue'
import ActionButton from '@/components/ui/ActionButton.vue'
import { formatDateOnly } from '@/utils/date'
import type { Pet } from '@/types/pet'

const props = defineProps<{
  pet: Pet
}>()

const emit = defineEmits<{
  edit: []
}>()

const hasAlerts = computed(
  () => Boolean(props.pet.allergies || props.pet.chronic_conditions),
)

const hasVet = computed(
  () => Boolean(props.pet.vet_name || props.pet.vet_clinic || props.pet.vet_phone),
)

const hasEmergency = computed(
  () =>
    Boolean(
      props.pet.emergency_contact_name || props.pet.emergency_contact_phone,
    ),
)

const hasInsurance = computed(
  () => Boolean(props.pet.insurance_provider || props.pet.insurance_policy),
)

const hasAny = computed(
  () =>
    hasAlerts.value ||
    hasVet.value ||
    hasEmergency.value ||
    hasInsurance.value ||
    Boolean(props.pet.notes),
)

const registeredAt = computed(() => formatDateOnly(props.pet.created_at))
</script>

<template>
  <article class="profile-card">
    <header class="profile-header">
      <h2 class="profile-title">
        <IconNotes :size="16" :stroke-width="1.75" aria-hidden="true" />
        Ficha médica y contactos
      </h2>
    </header>

    <template v-if="hasAny">
      <div v-if="hasAlerts" class="alerts">
        <div v-if="pet.allergies" class="alert-item">
          <IconAlertTriangle
            :size="16"
            :stroke-width="1.75"
            class="alert-icon"
            aria-hidden="true"
          />
          <div>
            <span class="alert-label">Alergias</span>
            <p class="alert-value">{{ pet.allergies }}</p>
          </div>
        </div>
        <div v-if="pet.chronic_conditions" class="alert-item">
          <IconHeartbeat
            :size="16"
            :stroke-width="1.75"
            class="alert-icon"
            aria-hidden="true"
          />
          <div>
            <span class="alert-label">Condiciones crónicas</span>
            <p class="alert-value">{{ pet.chronic_conditions }}</p>
          </div>
        </div>
      </div>

      <dl class="info-list">
        <div v-if="hasVet" class="info-row">
          <dt>Veterinario</dt>
          <dd>
            <span v-if="pet.vet_name" class="block">{{ pet.vet_name }}</span>
            <span v-if="pet.vet_clinic" class="block">{{ pet.vet_clinic }}</span>
            <span v-if="pet.vet_phone" class="block">{{ pet.vet_phone }}</span>
          </dd>
        </div>

        <div v-if="hasEmergency" class="info-row">
          <dt>Contacto de emergencia</dt>
          <dd>
            <span v-if="pet.emergency_contact_name" class="block">
              {{ pet.emergency_contact_name }}
            </span>
            <span v-if="pet.emergency_contact_phone" class="block">
              {{ pet.emergency_contact_phone }}
            </span>
          </dd>
        </div>

        <div v-if="hasInsurance" class="info-row">
          <dt>Seguro</dt>
          <dd>
            <span v-if="pet.insurance_provider" class="block">
              {{ pet.insurance_provider }}
            </span>
            <span v-if="pet.insurance_policy" class="block">
              Póliza {{ pet.insurance_policy }}
            </span>
          </dd>
        </div>

        <div v-if="pet.notes" class="info-row">
          <dt>Notas</dt>
          <dd>{{ pet.notes }}</dd>
        </div>
      </dl>
    </template>

    <div v-else class="empty-block">
      <p>Sin datos médicos adicionales por ahora.</p>
      <ActionButton variant="ghost" size="sm" @click="emit('edit')">
        Completar ficha
      </ActionButton>
    </div>

    <footer class="profile-footer">
      <span>Registrada el {{ registeredAt }}</span>
    </footer>
  </article>
</template>

<style scoped>
.profile-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  box-shadow: var(--shadow-sm);
  width: 100%;
}

.profile-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
}

.profile-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.alerts {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.alert-item {
  display: flex;
  align-items: flex-start;
  gap: var(--space-2);
  padding: var(--space-3);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  background: var(--color-bg-alt);
}

.alert-icon {
  color: var(--color-warning);
  flex-shrink: 0;
  margin-top: 2px;
}

.alert-label {
  display: block;
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.alert-value {
  margin: 2px 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.info-list {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.info-row {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-row dt {
  font-size: var(--text-xs);
  font-weight: 500;
  color: var(--color-text-tertiary);
}

.info-row dd {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.block {
  display: block;
}

.empty-block {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--space-2);
  padding: var(--space-3);
  border: 1px dashed var(--color-border);
  border-radius: var(--radius-md);
}

.empty-block p {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.profile-footer {
  padding-top: var(--space-3);
  border-top: 1px solid var(--color-border-light);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
</style>
