<script setup lang="ts">
import { computed } from 'vue'
import CoverageStatusBadge from '@/components/reports/CoverageStatusBadge.vue'
import WeightChart from '@/components/pet-detail/WeightChart.vue'
import { getPetSexLabel } from '@/constants/petProfile'
import {
  describeMedicationSchedule,
  getMedicationRouteLabel,
  getMedicationStatusLabel,
} from '@/constants/medication'
import { getHealthCatalogCategoryLabel } from '@/constants/healthRecord'
import { getExamStatusLabel } from '@/constants/exam'
import { getLifeStageLabel } from '@/constants/lifeStage'
import { PET_SIZE_LABELS, type PetSize } from '@/constants/petSize'
import { getSpeciesLabel } from '@/constants/species'
import type { PetHealthReport, ReportHealthRecord } from '@/types/report'
import { calculateAge, formatDateOnly } from '@/utils/date'
import { formatAge, formatWeight } from '@/utils/formatters'
import {
  calculateCoveragePercent,
  formatDoseProgress,
  formatFrequency,
} from '@/utils/report'

const props = defineProps<{
  report: PetHealthReport
}>()

interface RecordSection {
  key: string
  title: string
  emptyText: string
  records: ReportHealthRecord[]
}

const pet = computed(() => props.report.pet)

const speciesLabel = computed(() => getSpeciesLabel(pet.value.species))

const birthDateText = computed(() => {
  const date = formatDateOnly(pet.value.birth_date)
  return pet.value.birth_date_exact ? date : `${date} (aprox.)`
})

const ageText = computed(() => {
  const age = calculateAge(pet.value.birth_date)
  return formatAge(age.years, age.months)
})

const weightText = computed(() =>
  pet.value.weight_grams !== null ? formatWeight(pet.value.weight_grams) : '—',
)

const lifeStageText = computed(() =>
  pet.value.life_stage ? getLifeStageLabel(pet.value.life_stage) : '—',
)

const sizeText = computed(() => {
  const size = pet.value.size
  if (!size) return '—'
  return PET_SIZE_LABELS[size as PetSize] ?? size
})

const generatedAtText = computed(() => formatDateOnly(props.report.generated_at))

const profileRows = computed(() => {
  const p = pet.value
  const rows: { label: string; value: string }[] = []
  if (p.sex) rows.push({ label: 'Sexo', value: getPetSexLabel(p.sex) })
  if (p.color) rows.push({ label: 'Color', value: p.color })
  if (p.sterilized) rows.push({ label: 'Esterilizado', value: 'Sí' })
  if (p.microchip_number) {
    const date = p.microchip_date ? ` (${formatDateOnly(p.microchip_date)})` : ''
    rows.push({ label: 'Microchip', value: `${p.microchip_number}${date}` })
  }
  if (p.allergies) rows.push({ label: 'Alergias', value: p.allergies })
  if (p.chronic_conditions) rows.push({ label: 'Condiciones crónicas', value: p.chronic_conditions })
  const vet = [p.vet_name, p.vet_clinic, p.vet_phone].filter(Boolean).join(' · ')
  if (vet) rows.push({ label: 'Veterinario', value: vet })
  const emergency = [p.emergency_contact_name, p.emergency_contact_phone]
    .filter(Boolean)
    .join(' · ')
  if (emergency) rows.push({ label: 'Contacto de emergencia', value: emergency })
  const insurance = [p.insurance_provider, p.insurance_policy].filter(Boolean).join(' · ')
  if (insurance) rows.push({ label: 'Seguro', value: insurance })
  if (p.notes) rows.push({ label: 'Notas', value: p.notes })
  return rows
})

const weights = computed(() => props.report.weights ?? [])
const latestWeight = computed(() =>
  weights.value.length > 0 ? weights.value[weights.value.length - 1] : null,
)
const weightDeltaText = computed(() => {
  if (weights.value.length < 2) return null
  const latest = weights.value[weights.value.length - 1]
  const previous = weights.value[weights.value.length - 2]
  if (!latest || !previous) return null
  const delta = latest.weight_grams - previous.weight_grams
  const sign = delta > 0 ? '+' : delta < 0 ? '-' : ''
  return `${sign}${formatWeight(Math.abs(delta))}`
})

const coveragePercent = computed(() =>
  calculateCoveragePercent(
    props.report.coverage.up_to_date_count,
    props.report.coverage.total_required,
  ),
)

const recordSections = computed<RecordSection[]>(() => [
  {
    key: 'vaccines',
    title: 'Vacunas',
    emptyText: 'Sin vacunas registradas.',
    records: props.report.health_records.filter((record) => record.category === 'vaccine'),
  },
  {
    key: 'dewormings',
    title: 'Desparasitaciones',
    emptyText: 'Sin desparasitaciones registradas.',
    records: props.report.health_records.filter((record) => record.category === 'deworming'),
  },
])

function lastDoseText(record: ReportHealthRecord): string {
  return formatDateOnly(record.last_dose_date ?? record.application_date)
}
</script>

<template>
  <article class="report-document">
    <header class="report-header">
      <div class="report-brand">
        <div class="brand-mark" aria-hidden="true">🐾</div>
        <div>
          <p class="brand-name">My Pets</p>
          <p class="brand-sub">Bienestar animal</p>
        </div>
      </div>
      <div class="report-title-block">
        <h1 class="report-title">Informe de salud</h1>
        <p class="report-subtitle">
          {{ pet.name }} · Generado el {{ generatedAtText }}
        </p>
        <p v-if="report.owner_name" class="report-subtitle">
          Dueño: {{ report.owner_name }}
        </p>
      </div>
    </header>

    <!-- Datos de la mascota -->
    <section class="report-section">
      <h2 class="section-title">Datos de la mascota</h2>
      <dl class="info-grid">
        <div class="info-item">
          <dt>Nombre</dt>
          <dd>{{ pet.name }}</dd>
        </div>
        <div class="info-item">
          <dt>Especie</dt>
          <dd>{{ speciesLabel }}</dd>
        </div>
        <div class="info-item">
          <dt>Raza</dt>
          <dd>{{ pet.breed || '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Fecha de nacimiento</dt>
          <dd>{{ birthDateText }}</dd>
        </div>
        <div class="info-item">
          <dt>Edad</dt>
          <dd>{{ ageText }}</dd>
        </div>
        <div class="info-item">
          <dt>Peso</dt>
          <dd>{{ weightText }}</dd>
        </div>
        <div class="info-item">
          <dt>Etapa de vida</dt>
          <dd>{{ lifeStageText }}</dd>
        </div>
        <div class="info-item">
          <dt>Tamaño</dt>
          <dd>{{ sizeText }}</dd>
        </div>
        <div v-for="row in profileRows" :key="row.label" class="info-item info-item--wide">
          <dt>{{ row.label }}</dt>
          <dd>{{ row.value }}</dd>
        </div>
      </dl>
    </section>

    <!-- Historial de peso -->
    <section class="report-section">
      <div class="section-heading-row">
        <h2 class="section-title">Evolución de peso</h2>
        <span v-if="latestWeight" class="weight-current">
          Último: {{ formatWeight(latestWeight.weight_grams) }}
          <template v-if="weightDeltaText"> ({{ weightDeltaText }})</template>
        </span>
      </div>
      <p v-if="weights.length === 0" class="empty-text">
        Sin mediciones de peso registradas.
      </p>
      <template v-else>
        <WeightChart :entries="weights" class="report-chart" />
        <table class="report-table">
          <thead>
            <tr>
              <th>Fecha</th>
              <th>Peso</th>
              <th>Nota</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="weight in [...weights].reverse()" :key="weight.id">
              <td>{{ formatDateOnly(weight.measured_at) }}</td>
              <td class="cell-strong">{{ formatWeight(weight.weight_grams) }}</td>
              <td>{{ weight.notes || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </template>
    </section>

    <!-- Cobertura preventiva -->
    <section class="report-section">
      <div class="section-heading-row">
        <h2 class="section-title">Cobertura preventiva</h2>
        <CoverageStatusBadge :status="report.coverage.status" kind="pet" />
      </div>

      <p v-if="report.coverage.total_required === 0" class="empty-text">
        Sin esquema obligatorio definido para esta especie.
      </p>
      <template v-else>
        <p class="coverage-summary">
          {{ report.coverage.up_to_date_count }} de {{ report.coverage.total_required }}
          ítems al día
          <span v-if="coveragePercent !== null">({{ coveragePercent }}%)</span>
        </p>
        <table v-if="report.coverage.items.length > 0" class="report-table">
          <thead>
            <tr>
              <th>Ítem</th>
              <th>Categoría</th>
              <th>Última aplicación</th>
              <th>Próxima dosis</th>
              <th>Estado</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in report.coverage.items"
              :key="item.health_catalog_id"
            >
              <td>
                <span class="cell-strong">{{ item.name }}</span>
                <span class="cell-sub">{{ formatFrequency(item.frequency_months) }}</span>
              </td>
              <td>{{ getHealthCatalogCategoryLabel(item.category) }}</td>
              <td>{{ formatDateOnly(item.last_applied_date) }}</td>
              <td>{{ formatDateOnly(item.next_due_date) }}</td>
              <td>
                <CoverageStatusBadge :status="item.status" />
              </td>
            </tr>
          </tbody>
        </table>
      </template>
    </section>

    <!-- Vacunas y desparasitaciones -->
    <section
      v-for="section in recordSections"
      :key="section.key"
      class="report-section"
    >
      <h2 class="section-title">{{ section.title }}</h2>
      <p v-if="section.records.length === 0" class="empty-text">
        {{ section.emptyText }}
      </p>
      <ul v-else class="record-list">
        <li
          v-for="record in section.records"
          :key="record.id"
          class="record-item"
        >
          <div class="record-head">
            <h3 class="record-name">{{ record.name }}</h3>
            <span class="record-dose">
              {{ formatDoseProgress(record.applied_doses_count, record.total_doses) }}
            </span>
          </div>
          <div class="record-meta">
            <span>Aplicación inicial: {{ formatDateOnly(record.application_date) }}</span>
            <span>Última dosis: {{ lastDoseText(record) }}</span>
            <span>Próxima dosis: {{ formatDateOnly(record.next_dose_date) }}</span>
          </div>
          <p v-if="record.notes" class="record-notes">{{ record.notes }}</p>
          <div v-if="record.applications.length > 0" class="applications">
            <span class="applications-label">Aplicaciones:</span>
            <ul class="applications-list">
              <li
                v-for="application in record.applications"
                :key="application.id"
              >
                {{ formatDateOnly(application.application_date) }}<template
                  v-if="application.notes"
                > — {{ application.notes }}</template>
              </li>
            </ul>
          </div>
        </li>
      </ul>
    </section>

    <!-- Medicamentos y tratamientos -->
    <section class="report-section">
      <h2 class="section-title">Medicamentos y tratamientos</h2>
      <p v-if="!report.medications || report.medications.length === 0" class="empty-text">
        Sin medicamentos registrados.
      </p>
      <ul v-else class="record-list">
        <li v-for="med in report.medications" :key="med.id" class="record-item">
          <div class="record-head">
            <h3 class="record-name">{{ med.name }}</h3>
            <span class="record-dose">{{ getMedicationStatusLabel(med.status) }}</span>
          </div>
          <div class="record-meta">
            <span>{{ med.dose }} · {{ getMedicationRouteLabel(med.route) }}</span>
            <span>{{ describeMedicationSchedule(med) }}</span>
            <span>{{ formatDateOnly(med.start_date) }} — {{ med.end_date ? formatDateOnly(med.end_date) : 'sin fecha de fin' }}</span>
            <span v-if="med.prescriber">Indicado por {{ med.prescriber }}</span>
          </div>
          <p v-if="med.reason" class="record-notes">Motivo: {{ med.reason }}</p>
          <p v-if="med.instructions" class="record-notes">Indicaciones: {{ med.instructions }}</p>
        </li>
      </ul>
    </section>

    <!-- Exámenes -->
    <section class="report-section">
      <h2 class="section-title">Exámenes</h2>
      <p v-if="report.exams.length === 0" class="empty-text">
        Sin exámenes registrados.
      </p>
      <ul v-else class="record-list">
        <li v-for="exam in report.exams" :key="exam.id" class="record-item">
          <div class="record-head">
            <h3 class="record-name">{{ exam.name }}</h3>
            <span class="exam-status" :class="`exam-status--${exam.status}`">
              {{ getExamStatusLabel(exam.status) }}
            </span>
          </div>
          <div class="record-meta">
            <span v-if="exam.reason">Motivo: {{ exam.reason }}</span>
            <span>Programado: {{ formatDateOnly(exam.scheduled_date) }}</span>
            <span>Completado: {{ formatDateOnly(exam.completed_date) }}</span>
          </div>
          <p v-if="exam.notes" class="record-notes">{{ exam.notes }}</p>
          <table v-if="exam.results.length > 0" class="report-table results-table">
            <thead>
              <tr>
                <th>Parámetro</th>
                <th>Valor</th>
                <th>Unidad</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="result in exam.results" :key="result.id">
                <td>{{ result.parameter_name }}</td>
                <td>{{ result.value }}</td>
                <td>{{ result.unit ?? '—' }}</td>
              </tr>
            </tbody>
          </table>
        </li>
      </ul>
    </section>

    <footer class="report-footer">
      <p>Informe generado por My Pets el {{ generatedAtText }}.</p>
    </footer>
  </article>
</template>

<style scoped>
.report-document {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: clamp(var(--space-5), 4vw, var(--space-10));
  width: 100%;
  max-width: 860px;
  min-width: 0;
  box-sizing: border-box;
  margin: 0 auto;
  color: var(--color-text-primary);
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  box-shadow: var(--shadow-sm);
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}

.info-item--wide {
  grid-column: 1 / -1;
}

.weight-current {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}

.report-chart {
  margin-bottom: var(--space-4);
}

.report-section,
.record-item,
.report-table tr {
  break-inside: avoid;
  page-break-inside: avoid;
}

.report-table thead {
  display: table-header-group;
}

.report-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-4);
  flex-wrap: wrap;
  padding-bottom: var(--space-4);
  border-bottom: 2px solid var(--color-border);
}

.report-brand {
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
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  line-height: 1.2;
}

.brand-sub {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.report-title-block {
  text-align: right;
}

.report-title {
  font-size: var(--text-2xl);
  font-weight: 600;
  line-height: 1.2;
}

.report-subtitle {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  margin-top: var(--space-1);
}

.report-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.section-heading-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.section-title {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
  padding-bottom: var(--space-1);
  border-bottom: 1px solid var(--color-border-light);
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-3) var(--space-4);
}

.report-section {
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
}

@media (max-width: 640px) {
  .info-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 420px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-item dt {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.info-item dd {
  font-size: var(--text-sm);
  color: var(--color-text-primary);
}

.coverage-summary {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}

.empty-text {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
  font-style: italic;
}

.report-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm);
}

.report-table th {
  text-align: left;
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface-alt);
}

.report-table td {
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
  vertical-align: middle;
  color: var(--color-text-secondary);
}

.cell-strong {
  display: block;
  font-weight: 600;
  color: var(--color-text-primary);
}

.cell-sub {
  display: block;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.record-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.record-item {
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-md);
  padding: var(--space-3) var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  background: var(--color-surface-alt);
}

.record-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.record-name {
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}

.record-dose {
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  padding: 2px var(--space-2);
  border-radius: var(--radius-full);
}

.record-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1) var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
}

.record-notes {
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}

.applications {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: var(--text-xs);
  color: var(--color-text-secondary);
}

.applications-label {
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.applications-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-left: var(--space-4);
  list-style: disc;
}

.exam-status {
  font-size: var(--text-xs);
  font-weight: 600;
  padding: 2px var(--space-2);
  border-radius: var(--radius-full);
}

.exam-status--completed {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}

.exam-status--scheduled {
  background: #e8f1fb;
  color: #1d5f99;
}

.results-table {
  margin-top: var(--space-1);
  background: var(--color-surface);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.report-footer {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-3);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  text-align: center;
}

@media (max-width: 48em) {
  .info-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .report-title-block {
    text-align: left;
  }
}

@media (max-width: 30em) {
  .info-grid {
    grid-template-columns: 1fr;
  }

  .report-table {
    display: block;
    overflow-x: auto;
  }
}

@media print {
  .report-document {
    box-shadow: none;
    border: none;
    border-radius: 0;
    padding: 0;
    max-width: none;
    gap: var(--space-5);
  }

  .report-section,
  .record-item,
  .report-table tr {
    break-inside: avoid;
  }

  .record-item {
    background: transparent;
  }
}
</style>
