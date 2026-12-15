<script setup lang="ts">
import { computed } from 'vue'
import { getPetSexLabel } from '@/constants/petProfile'
import { getSpeciesLabel } from '@/constants/species'
import { getCoverageItemStatusLabel } from '@/constants/report'
import { calculateAge, formatDateOnly } from '@/utils/date'
import { formatAge, formatWeight } from '@/utils/formatters'
import type { PetHealthReport, ReportHealthRecord } from '@/types/report'

const props = defineProps<{
  report: PetHealthReport
}>()

const pet = props.report.pet

const speciesLabel = getSpeciesLabel(pet.species)
const birthDateText = pet.birth_date_exact
  ? formatDateOnly(pet.birth_date)
  : `${formatDateOnly(pet.birth_date)} (aprox.)`
const age = calculateAge(pet.birth_date)
const ageText = formatAge(age.years, age.months)
const generatedAtText = formatDateOnly(props.report.generated_at)

const vaccines = computed<ReportHealthRecord[]>(() =>
  (props.report.health_records ?? []).filter((record) => record.category === 'vaccine'),
)

function lastDoseDate(record: ReportHealthRecord): string | null {
  return record.last_dose_date ?? record.application_date ?? null
}

function coverageStatus(record: ReportHealthRecord): string {
  const item = props.report.coverage.items.find((i) => i.record_id === record.id)
  if (!item) return 'Registrada'
  return getCoverageItemStatusLabel(item.status)
}

function statusClass(record: ReportHealthRecord): string {
  const item = props.report.coverage.items.find((i) => i.record_id === record.id)
  return item ? `status--${item.status}` : 'status--registered'
}

function doseText(record: ReportHealthRecord): string {
  if (record.total_doses && record.total_doses > 0) {
    return `${record.applied_doses_count}/${record.total_doses}`
  }
  return `${record.applied_doses_count}`
}
</script>

<template>
  <article class="certificate">
    <header class="cert-header">
      <div class="brand">
        <div class="brand-mark" aria-hidden="true">🐾</div>
        <div>
          <p class="brand-name">My Pets</p>
          <p class="brand-sub">Bienestar animal</p>
        </div>
      </div>
      <div class="cert-title-block">
        <h1 class="cert-title">Certificado de vacunación</h1>
        <p class="cert-subtitle">Emitido el {{ generatedAtText }}</p>
      </div>
    </header>

    <section class="cert-section">
      <h2 class="section-title">Identificación de la mascota</h2>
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
          <dt>Sexo</dt>
          <dd>{{ getPetSexLabel(pet.sex) }}</dd>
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
          <dt>Peso actual</dt>
          <dd>{{ pet.weight_grams !== null ? formatWeight(pet.weight_grams) : '—' }}</dd>
        </div>
        <div class="info-item">
          <dt>Microchip</dt>
          <dd>{{ pet.microchip_number || '—' }}</dd>
        </div>
        <div v-if="report.owner_name" class="info-item info-item--wide">
          <dt>Dueño / responsable</dt>
          <dd>{{ report.owner_name }}</dd>
        </div>
      </dl>
    </section>

    <section class="cert-section">
      <h2 class="section-title">Vacunas registradas</h2>
      <p v-if="vaccines.length === 0" class="empty-text">
        No hay vacunas registradas para esta mascota.
      </p>
      <table v-else class="cert-table">
        <thead>
          <tr>
            <th>Vacuna</th>
            <th>Dosis</th>
            <th>Última aplicación</th>
            <th>Próxima dosis</th>
            <th>Estado</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="vaccine in vaccines" :key="vaccine.id">
            <td class="cell-strong">{{ vaccine.name }}</td>
            <td>{{ doseText(vaccine) }}</td>
            <td>{{ formatDateOnly(lastDoseDate(vaccine)) }}</td>
            <td>{{ formatDateOnly(vaccine.next_dose_date) }}</td>
            <td>
              <span class="status" :class="statusClass(vaccine)">
                {{ coverageStatus(vaccine) }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <footer class="cert-footer">
      <p class="disclaimer">
        Documento informativo generado por el dueño a partir de los registros cargados en My Pets.
        No sustituye un certificado veterinario oficial ni acredita autenticidad clínica.
      </p>
      <p class="generated">Generado por My Pets el {{ generatedAtText }}.</p>
    </footer>
  </article>
</template>

<style scoped>
.certificate {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: clamp(var(--space-5), 4vw, var(--space-10));
  max-width: 860px;
  margin: 0 auto;
  color: var(--color-text-primary);
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
  box-shadow: var(--shadow-sm);
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
.cert-header {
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
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  line-height: 1.2;
  margin: 0;
}
.brand-sub {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin: 0;
}
.cert-title-block {
  text-align: right;
}
.cert-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-xl);
  font-weight: 700;
}
.cert-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
.cert-section {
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
}
.info-item--wide {
  grid-column: 1 / -1;
}
.cert-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm);
}
.cert-table th,
.cert-table td {
  text-align: left;
  padding: var(--space-2) var(--space-3);
  border-bottom: 1px solid var(--color-border-light);
}
.cert-table th {
  font-size: var(--text-xs);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
}
.cert-table thead {
  display: table-header-group;
}
.cert-table tr {
  break-inside: avoid;
  page-break-inside: avoid;
}
.cell-strong {
  font-weight: 600;
}
.status {
  display: inline-block;
  padding: 2px 8px;
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
}
.status--up_to_date {
  background: #dcfce7;
  color: #166534;
}
.status--overdue {
  background: #fee2e2;
  color: #991b1b;
}
.status--missing {
  background: #fef9c3;
  color: #854d0e;
}
.empty-text {
  margin: 0;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}
.cert-footer {
  border-top: 1px solid var(--color-border-light);
  padding-top: var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}
.disclaimer {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  line-height: 1.5;
}
.generated {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}
@media print {
  .certificate {
    border: none;
    box-shadow: none;
    padding: 0;
    max-width: none;
  }
}
</style>
