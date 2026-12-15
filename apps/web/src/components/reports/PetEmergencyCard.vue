<script setup lang="ts">
import { computed } from 'vue'
import { getSpeciesLabel } from '@/constants/species'
import { getPetSexLabel } from '@/constants/petProfile'
import {
  describeMedicationSchedule,
  getMedicationRouteLabel,
} from '@/constants/medication'
import { calculateAge, formatDateOnly } from '@/utils/date'
import { formatAge, formatWeight } from '@/utils/formatters'
import type { Pet } from '@/types/pet'
import type { Medication } from '@/types/medication'

const props = defineProps<{
  pet: Pet
  medications: Medication[]
  ownerName?: string
}>()

const ageText = computed(() => {
  const age = calculateAge(props.pet.birth_date)
  return formatAge(age.years, age.months)
})

const activeMeds = computed(() =>
  props.medications.filter((m) => m.status === 'active'),
)

const generatedAt = formatDateOnly(new Date().toISOString())
</script>

<template>
  <article class="emergency-card">
    <header class="em-header">
      <div class="brand">
        <div class="brand-mark" aria-hidden="true">🐾</div>
        <div>
          <p class="brand-name">My Pets</p>
          <p class="brand-sub">Ficha de emergencia</p>
        </div>
      </div>
      <div class="em-title-block">
        <h1 class="em-title">{{ pet.name }}</h1>
        <p class="em-subtitle">Generada el {{ generatedAt }}</p>
      </div>
    </header>

    <section class="em-section">
      <h2 class="section-title">Identificación</h2>
      <dl class="info-grid">
        <div class="info-item">
          <dt>Especie</dt>
          <dd>{{ getSpeciesLabel(pet.species) }}</dd>
        </div>
        <div class="info-item">
          <dt>Raza</dt>
          <dd>{{ pet.breed || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Sexo</dt>
          <dd>{{ getPetSexLabel(pet.sex) }}</dd>
        </div>
        <div class="info-item">
          <dt>Edad</dt>
          <dd>{{ ageText }}</dd>
        </div>
        <div class="info-item">
          <dt>Peso actual</dt>
          <dd>{{ pet.weight_grams !== null ? formatWeight(pet.weight_grams) : '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Esterilizado</dt>
          <dd>{{ pet.sterilized ? 'Sí' : 'No' }}</dd>
        </div>
        <div class="info-item">
          <dt>Microchip</dt>
          <dd>{{ pet.microchip_number || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Color</dt>
          <dd>{{ pet.color || '—' }}</dd>
        </div>
        <div v-if="ownerName" class="info-item info-item--wide">
          <dt>Dueño / responsable</dt>
          <dd>{{ ownerName }}</dd>
        </div>
      </dl>
    </section>

    <section v-if="pet.allergies || pet.chronic_conditions" class="em-section">
      <h2 class="section-title">Alertas médicas</h2>
      <div class="alert-grid">
        <div v-if="pet.allergies" class="alert-box alert-box--danger">
          <span class="alert-label">Alergias</span>
          <p>{{ pet.allergies }}</p>
        </div>
        <div v-if="pet.chronic_conditions" class="alert-box alert-box--warn">
          <span class="alert-label">Condiciones crónicas</span>
          <p>{{ pet.chronic_conditions }}</p>
        </div>
      </div>
    </section>

    <section class="em-section">
      <h2 class="section-title">Medicamentos activos</h2>
      <p v-if="activeMeds.length === 0" class="empty-text">Sin medicamentos activos.</p>
      <ul v-else class="med-list">
        <li v-for="med in activeMeds" :key="med.id" class="med-item">
          <div class="med-head">
            <strong>{{ med.name }}</strong>
            <span>{{ med.dose }} · {{ getMedicationRouteLabel(med.route) }}</span>
          </div>
          <p class="med-schedule">{{ describeMedicationSchedule(med) }}</p>
          <p v-if="med.instructions" class="med-note">{{ med.instructions }}</p>
        </li>
      </ul>
    </section>

    <section class="em-section">
      <h2 class="section-title">Contactos</h2>
      <dl class="info-grid">
        <div class="info-item">
          <dt>Veterinario</dt>
          <dd>{{ pet.vet_name || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Clínica</dt>
          <dd>{{ pet.vet_clinic || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Teléfono veterinario</dt>
          <dd>{{ pet.vet_phone || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Contacto de emergencia</dt>
          <dd>
            {{ pet.emergency_contact_name || '—' }}
            <template v-if="pet.emergency_contact_phone"> · {{ pet.emergency_contact_phone }}</template>
          </dd>
        </div>
        <div v-if="pet.insurance_provider" class="info-item info-item--wide">
          <dt>Seguro</dt>
          <dd>{{ pet.insurance_provider }}<template v-if="pet.insurance_policy"> · {{ pet.insurance_policy }}</template></dd>
        </div>
      </dl>
    </section>

    <section v-if="pet.notes" class="em-section">
      <h2 class="section-title">Notas</h2>
      <p class="notes-text">{{ pet.notes }}</p>
    </section>

    <footer class="em-footer">
      <p>
        Información cargada por el dueño en My Pets el {{ generatedAt }}. Verificar con el
        veterinario tratante.
      </p>
    </footer>
  </article>
</template>

<style scoped>
.emergency-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: clamp(var(--space-5), 4vw, var(--space-10));
  max-width: 820px;
  margin: 0 auto;
  color: var(--color-text-primary);
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  box-shadow: var(--shadow-sm);
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.em-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
  padding-bottom: var(--space-4);
  border-bottom: 2px solid var(--color-border);
}
.brand {
  display: flex;
  align-items: center;
  gap: var(--space-3);
}
.brand-mark {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-md);
  background: var(--color-accent-light);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.25rem;
}
.brand-name {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
}
.brand-sub {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.em-title-block {
  text-align: right;
}
.em-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 700;
}
.em-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.em-section {
  break-inside: avoid;
  page-break-inside: avoid;
}
.section-title {
  margin: 0 0 var(--space-3);
  font-size: var(--text-sm);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-text-tertiary);
}
.info-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-3) var(--space-5);
  margin: 0;
}
.info-item dt {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin-bottom: 2px;
}
.info-item dd {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: 500;
  overflow-wrap: anywhere;
}
.info-item--wide {
  grid-column: 1 / -1;
}
.alert-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: var(--space-3);
}
.alert-box {
  border-radius: var(--radius-lg);
  padding: var(--space-4);
}
.alert-box--danger {
  background: #fee2e2;
  border: 1px solid #fecaca;
}
.alert-box--warn {
  background: #fef9c3;
  border: 1px solid #fde68a;
}
.alert-label {
  display: block;
  font-size: var(--text-xs);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 4px;
}
.alert-box p {
  margin: 0;
  font-size: var(--text-sm);
  line-height: 1.45;
  color: var(--color-text-primary);
  overflow-wrap: anywhere;
}
.empty-text {
  margin: 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.med-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.med-item {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-3) var(--space-4);
}
.med-head {
  display: flex;
  justify-content: space-between;
  gap: var(--space-2);
  flex-wrap: wrap;
  font-size: var(--text-sm);
}
.med-schedule {
  margin: var(--space-1) 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}
.med-note {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.notes-text {
  margin: 0;
  font-size: var(--text-sm);
  line-height: 1.5;
  color: var(--color-text-secondary);
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.em-footer {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-4);
}
.em-footer p {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  line-height: 1.5;
}
@media (max-width: 560px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
  .em-title-block {
    text-align: left;
  }
}
@media print {
  .emergency-card {
    border: none;
    box-shadow: none;
    padding: 0;
    max-width: none;
  }
}
</style>
