<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { IconPlus, IconHeartbeat } from '@tabler/icons-vue'
import MedicationFormModal from '@/components/pet-detail/MedicationFormModal.vue'
import MedicationCard from '@/components/pet-detail/MedicationCard.vue'
import {
  useMedications,
  useDeleteMedication,
  useUpdateMedicationStatus,
} from '@/composables/useMedications'
import type { Medication } from '@/types/medication'

const route = useRoute()
const petId = computed(() => String(route.params.id))

const { data: medsData, isLoading, isError, refetch } = useMedications(petId)
const deleteMutation = useDeleteMedication()
const statusMutation = useUpdateMedicationStatus()

const medications = computed<Medication[]>(() => medsData.value ?? [])
const active = computed(() => medications.value.filter((m) => m.status === 'active'))
const paused = computed(() => medications.value.filter((m) => m.status === 'paused'))
const finished = computed(() => medications.value.filter((m) => m.status === 'finished'))

const showForm = ref(false)
const editing = ref<Medication | null>(null)
const toDelete = ref<Medication | null>(null)

function openCreate() {
  editing.value = null
  showForm.value = true
}

function openEdit(med: Medication) {
  editing.value = med
  showForm.value = true
}

async function changeStatus(med: Medication, status: 'active' | 'paused' | 'finished') {
  await statusMutation.mutateAsync({ id: med.id, status })
}

async function confirmDelete() {
  if (!toDelete.value) return
  await deleteMutation.mutateAsync(toDelete.value.id)
  toDelete.value = null
}
</script>

<template>
  <div class="meds-view">
    <header class="meds-header">
      <div>
        <h2 class="meds-title">
          <IconHeartbeat :size="20" :stroke-width="1.75" />
          Medicamentos y tratamientos
        </h2>
        <p class="meds-subtitle">Dosis, horarios y registro de tomas</p>
      </div>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Nuevo medicamento
      </button>
    </header>

    <div v-if="isLoading" class="state-box" role="status">Cargando medicamentos…</div>
    <div v-else-if="isError" class="state-box state-box--error" role="alert">
      <p>No se pudieron cargar los medicamentos.</p>
      <button type="button" class="btn-secondary" @click="refetch()">Reintentar</button>
    </div>

    <div v-else-if="medications.length === 0" class="state-box state-box--empty">
      <p class="empty-title">Sin medicamentos registrados</p>
      <p class="empty-text">
        Agregá tratamientos con su dosis y horarios para llevar el control de tomas.
      </p>
      <button type="button" class="btn-add" @click="openCreate">
        <IconPlus :size="16" :stroke-width="2.5" />
        Registrar primer medicamento
      </button>
    </div>

    <template v-else>
      <section v-if="active.length > 0" class="med-group">
        <h3 class="group-title">Activos ({{ active.length }})</h3>
        <MedicationCard
          v-for="med in active"
          :key="med.id"
          :medication="med"
          :pending="statusMutation.isPending.value || deleteMutation.isPending.value"
          @edit="openEdit(med)"
          @delete="toDelete = med"
          @status="changeStatus(med, $event)"
        />
      </section>

      <section v-if="paused.length > 0" class="med-group">
        <h3 class="group-title">Pausados ({{ paused.length }})</h3>
        <MedicationCard
          v-for="med in paused"
          :key="med.id"
          :medication="med"
          :pending="statusMutation.isPending.value || deleteMutation.isPending.value"
          @edit="openEdit(med)"
          @delete="toDelete = med"
          @status="changeStatus(med, $event)"
        />
      </section>

      <section v-if="finished.length > 0" class="med-group">
        <h3 class="group-title">Finalizados ({{ finished.length }})</h3>
        <MedicationCard
          v-for="med in finished"
          :key="med.id"
          :medication="med"
          :pending="statusMutation.isPending.value || deleteMutation.isPending.value"
          @edit="openEdit(med)"
          @delete="toDelete = med"
          @status="changeStatus(med, $event)"
        />
      </section>
    </template>

    <MedicationFormModal
      v-if="showForm"
      :pet-id="petId"
      :medication="editing"
      @close="showForm = false; editing = null"
    />

    <Teleport to="body">
      <div v-if="toDelete" class="modal-backdrop" @click.self="toDelete = null">
        <div class="confirm-modal" v-focus-trap aria-modal="true" role="dialog" aria-label="Eliminar medicamento">
          <h3>¿Eliminar {{ toDelete.name }}?</h3>
          <p>Se eliminará el medicamento y todo su historial de tomas.</p>
          <div class="confirm-actions">
            <button type="button" class="btn-secondary" @click="toDelete = null">Cancelar</button>
            <button
              type="button"
              class="btn-danger"
              :disabled="deleteMutation.isPending.value"
              @click="confirmDelete"
            >
              Eliminar
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.meds-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.meds-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}
.meds-title {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.meds-subtitle {
  margin: var(--space-1) 0 0;
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}
.btn-add {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  border: none;
  border-radius: var(--radius-md);
  background: var(--color-accent);
  color: var(--color-text-inverse);
  font-size: var(--text-sm);
  font-weight: 600;
  padding: var(--space-2) var(--space-4);
  cursor: pointer;
}
.med-group {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
}
.group-title {
  margin: 0;
  font-size: var(--text-xs);
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-tertiary);
}
.state-box {
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-tertiary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
}
.state-box--error {
  color: var(--color-error);
}
.empty-title {
  margin: 0;
  font-weight: 600;
  color: var(--color-text-primary);
}
.empty-text {
  margin: 0;
  max-width: 360px;
}
.btn-secondary,
.btn-danger {
  border-radius: var(--radius-md);
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  font-weight: 600;
  cursor: pointer;
}
.btn-secondary {
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  color: var(--color-text-primary);
}
.btn-danger {
  border: none;
  background: var(--color-error);
  color: #fff;
}
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(26, 26, 24, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--space-4);
}
.confirm-modal {
  background: var(--color-surface);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  padding: var(--space-6);
  max-width: 400px;
  width: 100%;
}
.confirm-modal h3 {
  margin: 0 0 var(--space-2);
  font-family: var(--font-display);
  font-size: var(--text-lg);
}
.confirm-modal p {
  margin: 0 0 var(--space-4);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  line-height: 1.5;
}
.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-3);
}
</style>
