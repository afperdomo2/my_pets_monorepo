<script setup lang="ts">
import ConfirmDeleteModal from '@/components/health-tabs/ConfirmDeleteModal.vue'
import ExamEditModal from '@/components/health-tabs/ExamEditModal.vue'
import ExamResultsModal from '@/components/health-tabs/ExamResultsModal.vue'
import ExamCard from '@/components/pet-detail/ExamCard.vue'
import HealthListPanel from '@/components/pet-detail/HealthListPanel.vue'
import DatePicker from '@/components/ui/DatePicker.vue'
import { useGetExamsByPet, useCreateExam, useDeleteExam } from '@/composables/useExams'
import { PER_PAGE_DEFAULT } from '@/constants/pagination'
import type { Exam } from '@/types/exam'
import { IconCalendar, IconPlus, IconStethoscope } from '@tabler/icons-vue'
import { computed, ref, type Ref } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const petId = computed(() => String(route.params.id))

const page = ref(1)
const perPage = ref(PER_PAGE_DEFAULT)

const { data, isLoading, isError, refresh } = useGetExamsByPet(petId as Ref<string>, page, perPage)

const records = computed(() => data.value?.data ?? [])
const total = computed(() => data.value?.total ?? 0)
const totalPages = computed(() => data.value?.total_pages ?? 0)

// ── Modals state ──
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showResultsModal = ref(false)
const showConfirmModal = ref(false)

const examIdToEdit = ref<string | null>(null)
const examIdToView = ref<string | null>(null)
const recordToDelete = ref<Exam | null>(null)
const deletingId = ref<string | null>(null)

// ── Create form state ──
const examName = ref('')
const examReason = ref('')
const examScheduledDate = ref('')
const examNotes = ref('')
const isCompleted = ref(false)
const examCompletedDate = ref('')

const examFields = ref<{ name: string; value: string; unit: string }[]>([
  { name: '', value: '', unit: '' },
])

function addField() {
  examFields.value.push({ name: '', value: '', unit: '' })
}

function removeField(index: number) {
  examFields.value.splice(index, 1)
}

function resetCreateForm() {
  examName.value = ''
  examReason.value = ''
  examScheduledDate.value = ''
  examNotes.value = ''
  isCompleted.value = false
  examCompletedDate.value = ''
  examFields.value = [{ name: '', value: '', unit: '' }]
}

function openCreate() {
  resetCreateForm()
  showCreateModal.value = true
}

function openEdit(exam: Exam) {
  examIdToEdit.value = exam.id
  showEditModal.value = true
}

function openResults(exam: Exam) {
  examIdToView.value = exam.id
  showResultsModal.value = true
}

function openDeleteConfirm(exam: Exam) {
  recordToDelete.value = exam
  showConfirmModal.value = true
}

// ── Mutations ──
const createExam = useCreateExam()
const deleteExam = useDeleteExam()

function getResultsFromFields(): Array<{ parameter_name: string; value: string; unit?: string }> {
  return examFields.value
    .filter(f => f.name.trim() && f.value.trim())
    .map(f => ({
      parameter_name: f.name.trim(),
      value: f.value.trim(),
      unit: f.unit.trim() || undefined,
    }))
}

async function saveExam() {
  const results = getResultsFromFields()

  const payload: {
    pet_id: string
    name: string
    reason?: string
    scheduled_date?: string
    notes?: string
    status?: 'scheduled' | 'completed'
    completed_date?: string
    results?: Array<{ parameter_name: string; value: string; unit?: string }>
  } = {
    pet_id: petId.value,
    name: examName.value,
    reason: examReason.value || undefined,
    scheduled_date: examScheduledDate.value || undefined,
    notes: examNotes.value || undefined,
  }

  if (isCompleted.value) {
    payload.status = 'completed'
    payload.completed_date = examCompletedDate.value || undefined
    payload.results = results
  }

  await createExam.mutateAsync(payload)
  showCreateModal.value = false
}

async function handleDeleteConfirm() {
  if (!recordToDelete.value) return
  deletingId.value = recordToDelete.value.id
  try {
    await deleteExam.mutateAsync({ id: recordToDelete.value.id, petId: petId.value })
    showConfirmModal.value = false
    recordToDelete.value = null
  } finally {
    deletingId.value = null
  }
}
</script>

<template>
  <div class="tab-view">
    <HealthListPanel
      v-model:page="page"
      v-model:per-page="perPage"
      title="Historial de Exámenes"
      :icon="IconStethoscope"
      :total="total"
      :total-pages="totalPages"
      :loading="isLoading"
      :error="isError"
      :empty="records.length === 0"
      empty-text="No hay exámenes registrados"
      empty-action-label="Registrar primer examen"
      @refresh="refresh"
      @create="openCreate"
    >
      <ExamCard
        v-for="exam in records"
        :key="exam.id"
        :exam="exam"
        :deleting="deletingId === exam.id || deleteExam.isPending.value"
        @view="openResults"
        @edit="openEdit"
        @delete="openDeleteConfirm"
      />
    </HealthListPanel>

    <!-- Modal crear examen -->
    <Teleport to="body">
      <div v-if="showCreateModal" class="modal-backdrop" @click.self="showCreateModal = false">
        <div class="modal-container">
          <div class="modal-header">
            <h2>Registrar examen</h2>
            <button class="btn-close" @click="showCreateModal = false">✕</button>
          </div>

          <div class="modal-body">
            <div class="field">
              <label class="field-label">Nombre del examen <span class="required">*</span></label>
              <input
                v-model="examName"
                class="field-input"
                placeholder="Ej: Análisis de sangre, Perfil renal..."
              />
            </div>

            <div class="field">
              <label class="field-label">Motivo/Razón (opcional)</label>
              <textarea
                v-model="examReason"
                class="field-textarea"
                rows="2"
                placeholder="Motivo del examen..."
              />
            </div>

            <div class="field">
              <label class="field-label">Fecha programada</label>
              <div class="date-picker-row">
                <DatePicker
                  v-model="examScheduledDate"
                  placeholder="Seleccionar fecha"
                  unique-id="exam-scheduled-date"
                />
              </div>
            </div>

            <div class="field">
              <label class="field-toggle">
                <input v-model="isCompleted" type="checkbox" class="toggle-checkbox" />
                <span class="toggle-label">El examen ya está completado</span>
              </label>
            </div>

            <div v-if="isCompleted" class="completed-section">
              <div class="field">
                <label class="field-label">Fecha de realización <span class="required">*</span></label>
                <div class="date-picker-row">
                  <DatePicker
                    v-model="examCompletedDate"
                    :max-date="new Date()"
                    placeholder="Seleccionar fecha"
                    unique-id="exam-completed-date"
                  />
                  <button
                    type="button"
                    class="btn-today"
                    @click="examCompletedDate = new Date().toISOString().split('T')[0] ?? ''"
                  >
                    <IconCalendar :size="16" :stroke-width="2" />
                    Hoy
                  </button>
                </div>
              </div>

              <div class="fields-section">
                <div class="fields-header">
                  <label class="field-label">Resultados (campos dinámicos)</label>
                  <button type="button" class="btn-add-field" @click="addField">
                    <IconPlus :size="14" :stroke-width="2.5" />
                    Añadir campo
                  </button>
                </div>

                <div class="dynamic-fields">
                  <div
                    v-for="(field, idx) in examFields"
                    :key="idx"
                    class="dynamic-field-row"
                  >
                    <input
                      v-model="field.name"
                      class="field-input field-name"
                      placeholder="Parámetro (ej: Glucosa)"
                    />
                    <input
                      v-model="field.value"
                      class="field-input field-value"
                      placeholder="Valor"
                    />
                    <input
                      v-model="field.unit"
                      class="field-input field-unit"
                      placeholder="Unidad"
                    />
                    <button
                      v-if="examFields.length > 1"
                      type="button"
                      class="btn-remove-field"
                      @click="removeField(idx)"
                    >
                      ✕
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <div class="field">
              <label class="field-label">Notas adicionales</label>
              <textarea
                v-model="examNotes"
                class="field-textarea"
                rows="3"
                placeholder="Observaciones del veterinario..."
              />
            </div>
          </div>

          <div class="modal-footer">
            <button class="btn-cancel" @click="showCreateModal = false">Cancelar</button>
            <button
              class="btn-save"
              :disabled="!examName || (isCompleted && !examCompletedDate) || createExam.isPending.value"
              @click="saveExam"
            >
              <span v-if="createExam.isPending.value" class="spinner-sm" />
              Registrar examen
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Modal editar examen -->
    <ExamEditModal
      v-if="showEditModal && examIdToEdit"
      :exam-id="examIdToEdit"
      @close="showEditModal = false; examIdToEdit = null"
      @updated="refresh"
    />

    <!-- Modal ver resultados -->
    <ExamResultsModal
      v-if="showResultsModal && examIdToView"
      :exam-id="examIdToView"
      @close="showResultsModal = false; examIdToView = null"
    />

    <!-- Modal confirmar eliminación -->
    <ConfirmDeleteModal
      v-model="showConfirmModal"
      :record-name="recordToDelete?.name ?? ''"
      record-type="exam"
      :deleting="deleteExam.isPending.value"
      @confirm="handleDeleteConfirm"
    />
  </div>
</template>

<style scoped>
.tab-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

/* ── Modal (create) ───────────────── */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(26, 26, 24, 0.5);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}

.modal-container {
  background: var(--color-surface);
  width: min(500px, 100%);
  max-height: 90vh;
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-light);
}

.modal-header h2 {
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  margin: 0;
}

.btn-close {
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: var(--text-lg);
}

.modal-body {
  padding: var(--space-5);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.field-label {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
}

.required {
  color: var(--color-error);
}

.field-input,
.field-textarea {
  padding: var(--space-2) var(--space-3);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg);
  font-family: var(--font-body);
}

.field-input:focus,
.field-textarea:focus {
  outline: none;
  border-color: var(--color-accent);
}

.field-textarea {
  resize: vertical;
}

.date-picker-row {
  display: flex;
  gap: var(--space-2);
}

.btn-today {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-3);
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
  border: 1px solid var(--color-accent);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}

.field-toggle {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  cursor: pointer;
}

.toggle-checkbox {
  width: 16px;
  height: 16px;
  cursor: pointer;
}

.toggle-label {
  font-size: var(--text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
}

.completed-section {
  padding: var(--space-3);
  background: var(--color-bg);
  border-radius: var(--radius-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}

.fields-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.fields-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.btn-add-field {
  display: inline-flex;
  align-items: center;
  gap: var(--space-1);
  padding: var(--space-1) var(--space-2);
  background: transparent;
  color: var(--color-accent);
  border: 1px dashed var(--color-accent);
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
  font-weight: 600;
  cursor: pointer;
}

.dynamic-fields {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.dynamic-fields .field-input {
  background: #fff;
}

.dynamic-field-row {
  display: flex;
  gap: var(--space-2);
  align-items: center;
}

.field-name {
  flex: 2;
}

.field-value {
  flex: 1;
  min-width: 80px;
}

.field-unit {
  flex: 1;
  min-width: 60px;
}

.btn-remove-field {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  cursor: pointer;
  color: var(--color-text-tertiary);
  flex-shrink: 0;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
  padding: var(--space-4) var(--space-5);
  border-top: 1px solid var(--color-border-light);
}

.btn-cancel {
  padding: var(--space-2) var(--space-4);
  background: transparent;
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-save {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  background: var(--color-accent);
  color: #fff;
  border: none;
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}

.btn-save:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.spinner-sm {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255,255,255,0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
