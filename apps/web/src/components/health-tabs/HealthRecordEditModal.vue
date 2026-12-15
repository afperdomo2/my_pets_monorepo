<script setup lang="ts">
import VaccineApplicationsList from '@/components/health-tabs/VaccineApplicationsList.vue'
import { useGetHealthRecord, useUpdateHealthRecord } from '@/composables/useHealthRecords'
import type { HealthRecord } from '@/types/healthRecord'
import { IconCheck, IconInfoCircle, IconX } from '@tabler/icons-vue'
import { computed, onMounted, onUnmounted, ref, toRef, watch } from 'vue'

onMounted(() => {
  document.body.style.overflow = 'hidden'
})

onUnmounted(() => {
  document.body.style.overflow = ''
})

const props = defineProps<{
  recordId: string
  category: 'vaccine' | 'deworming'
}>()

const emit = defineEmits<{
  close: []
  updated: [record: HealthRecord]
}>()

const recordIdRef = toRef(props, 'recordId')
const { data: record, isSuccess, isLoading } = useGetHealthRecord(recordIdRef)

const name = ref('')
const note = ref('')
const totalDoses = ref<number | null>(null)
const appliedDosesCount = ref(0)

watch(record, (r) => {
  if (!r) return
  name.value = r.name
  note.value = r.notes || ''
  totalDoses.value = r.total_doses ?? null
  appliedDosesCount.value = r.applied_doses_count ?? 0
}, { immediate: true })

const totalDosesMin = computed(() => {
  return Math.max(1, appliedDosesCount.value)
})

const totalDosesError = computed(() => {
  if (totalDoses.value === null) return ''
  if (totalDoses.value < appliedDosesCount.value) {
    return `No puede ser menor a las dosis aplicadas (${appliedDosesCount.value})`
  }
  return ''
})

const updateRecord = useUpdateHealthRecord()

const canSave = computed(() => {
  if (!name.value.trim()) return false
  if (totalDosesError.value) return false
  return true
})

async function save() {
  if (!canSave.value) return

  try {
    const updated = await updateRecord.mutateAsync({
      id: props.recordId,
      payload: {
        category: props.category,
        name: name.value.trim(),
        notes: note.value.trim() || undefined,
        total_doses: totalDoses.value !== null && totalDoses.value > 0
          ? totalDoses.value
          : null,
      },
    })
    emit('updated', updated)
    emit('close')
  } catch (e) {
    console.error('Error al actualizar registro:', e)
  }
}

const modalTitle = computed(() => {
  return props.category === 'vaccine' ? 'Editar vacuna' : 'Editar desparasitación'
})

const nameLabel = computed(() => {
  return props.category === 'vaccine' ? 'Nombre de la vacuna' : 'Nombre del antiparasitario'
})

const namePlaceholder = computed(() => {
  return props.category === 'vaccine' ? 'Ej: Vacuna contra la rabia' : 'Ej: Antiparasitario externo'
})
</script>

<template>
  <Teleport to="body">
    <div class="modal-backdrop" @click.self="emit('close')">
      <div class="modal-container">
        <!-- Header -->
        <div class="modal-header">
          <h2>{{ modalTitle }}</h2>
          <button class="btn-close" @click="emit('close')">
            <IconX :size="18" :stroke-width="2" />
          </button>
        </div>

        <!-- Body -->
        <div class="modal-body">
          <div v-if="isLoading" class="loading-state">
            <div class="spinner" />
            <p>Cargando registro...</p>
          </div>

          <template v-else-if="isSuccess">
            <!-- Nombre -->
            <div class="field-group">
              <label class="field-label">
                {{ nameLabel }} <span class="required">*</span>
              </label>
              <input
                v-model="name"
                class="field-input"
                :placeholder="namePlaceholder"
                autofocus
              />
            </div>

            <!-- Dosis aplicadas + Total de dosis en una fila -->
            <div class="doses-row">
              <div class="doses-row__field">
                <label class="field-label">Dosis aplicadas</label>
                <div class="readonly-field">
                  <IconInfoCircle :size="16" :stroke-width="2" />
                  <span>{{ appliedDosesCount }}</span>
                </div>
              </div>
              <div class="doses-row__field">
                <label class="field-label">
                  Total de dosis <span class="optional">(opcional)</span>
                </label>
                <input
                  v-model.number="totalDoses"
                  type="number"
                  :min="totalDosesMin"
                  class="field-input field-input--white"
                  :class="{ 'field-input--error': totalDosesError }"
                  placeholder="Ej: 3"
                />
                <span v-if="totalDosesError" class="field-error">{{ totalDosesError }}</span>
                <span v-else class="field-help">Mínimo {{ totalDosesMin }}</span>
              </div>
            </div>

            <!-- Nota -->
            <div class="field-group">
              <label class="field-label">
                Nota <span class="optional">(opcional)</span>
              </label>
              <textarea
                v-model="note"
                class="note-input"
                rows="4"
                placeholder="Ej: Lote #12345, veterinatoria donde se aplicó..."
              />
            </div>

            <!-- Dosis aplicadas -->
            <VaccineApplicationsList
              v-if="record?.vaccine_applications && record.vaccine_applications.length > 0"
              :applications="record.vaccine_applications"
              :category="props.category"
            />
          </template>
        </div>

        <!-- Footer -->
        <div class="modal-footer">
          <div class="footer-spacer" />
          <button
            class="btn-cancel"
            @click="emit('close')"
          >
            Cancelar
          </button>
          <button
            class="btn-save"
            :disabled="!canSave || updateRecord.isPending.value"
            @click="save"
          >
            <span v-if="updateRecord.isPending.value" class="btn-spinner" />
            <template v-else>
              <IconCheck :size="16" :stroke-width="2.5" />
              Guardar cambios
            </template>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
/* ── Backdrop ──────────────────────────────────────────────── */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: var(--color-overlay);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}

/* ── Modal container ───────────────────────────────────────── */
.modal-container {
  background: var(--color-surface);
  width: min(520px, 100%);
  max-height: min(90vh, 700px);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* ── Header ────────────────────────────────────────────────── */
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-4) var(--space-5);
  border-bottom: 1px solid var(--color-border-light);
  flex-shrink: 0;
}

.modal-header h2 {
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
  margin: 0;
}

.btn-close {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  color: var(--color-text-tertiary);
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.btn-close:hover {
  background: var(--color-bg-alt);
  color: var(--color-text-primary);
}

/* ── Body ──────────────────────────────────────────────────── */
.modal-body {
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  overflow-y: auto;
  flex: 1;
}

/* ── Campos del formulario ────────────────────────────────── */
.field-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.field-label {
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
  margin-bottom: var(--space-1);
  display: block;
}

.required {
  color: var(--color-error);
  font-weight: 700;
}

.optional {
  color: var(--color-text-tertiary);
  font-weight: 400;
  font-size: var(--text-xs);
}

.field-input {
  width: 100%;
  padding: var(--space-2) var(--space-3);
  min-height: 44px;
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  background: var(--color-surface);
  transition: border-color var(--transition-fast);
  box-sizing: border-box;
}

.field-input:focus {
  border-color: var(--color-accent);
  outline: none;
}

.field-input--white {
  background: #fff;
}

.field-help {
  display: block;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin-top: 4px;
  line-height: 1.4;
}

.field-input--error {
  border-color: var(--color-error) !important;
}

.field-error {
  display: block;
  font-size: var(--text-xs);
  color: var(--color-error);
  margin-top: 4px;
  line-height: 1.4;
}

.doses-row {
  display: flex;
  gap: var(--space-3);
}

.doses-row__field {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  min-width: 0;
}

@media (max-width: 480px) {
  .doses-row {
    flex-direction: column;
  }
}

.readonly-field {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-3);
  min-height: 44px;
  background: var(--color-bg);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-secondary);
  box-sizing: border-box;
}

.readonly-field svg {
  color: var(--color-accent);
  flex-shrink: 0;
}

.note-input {
  width: 100%;
  padding: var(--space-3);
  border: 1.5px solid var(--color-border-light);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  background: var(--color-surface);
  resize: vertical;
  min-height: 100px;
  font-family: var(--font-body);
  box-sizing: border-box;
  transition: border-color var(--transition-fast);
}

.note-input:focus {
  border-color: var(--color-accent);
  outline: none;
}

/* ── Footer ───────────────────────────────────────────────── */
.modal-footer {
  display: flex;
  align-items: center;
  padding: var(--space-3) var(--space-5);
  border-top: 1px solid var(--color-border-light);
  gap: var(--space-3);
  flex-shrink: 0;
}

.footer-spacer {
  flex: 1;
}

.btn-cancel {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4);
  min-height: 44px;
  background: transparent;
  color: var(--color-text-secondary);
  border: 1.5px solid var(--color-border);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
  transition: background var(--transition-fast), border-color var(--transition-fast);
}

.btn-cancel:hover {
  background: var(--color-bg-alt);
  border-color: var(--color-text-tertiary);
}

.btn-save {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-5);
  min-height: 44px;
  background: var(--color-success);
  color: #fff;
  border: none;
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
  transition: background var(--transition-fast);
}

.btn-save:hover:not(:disabled) {
  background: #256644;
}

.btn-save:disabled {
  background: var(--color-border);
  color: var(--color-text-tertiary);
  cursor: not-allowed;
}

.btn-spinner {
  display: inline-block;
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255,255,255,0.35);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

.spinner {
  width: 32px;
  height: 32px;
  border: 3px solid var(--color-border);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--space-10) var(--space-4);
  gap: var(--space-3);
  color: var(--color-text-tertiary);
  text-align: center;
}

.loading-state p {
  margin: 0;
  font-size: var(--text-sm);
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
