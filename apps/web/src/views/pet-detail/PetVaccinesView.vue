<script setup lang="ts">
import ConfirmDeleteModal from '@/components/health-tabs/ConfirmDeleteModal.vue'
import HealthRecordCreateModal from '@/components/health-tabs/HealthRecordCreateModal.vue'
import HealthRecordEditModal from '@/components/health-tabs/HealthRecordEditModal.vue'
import VaccineApplicationModal from '@/components/health-tabs/VaccineApplicationModal.vue'
import HealthListPanel from '@/components/pet-detail/HealthListPanel.vue'
import HealthRecordCard from '@/components/pet-detail/HealthRecordCard.vue'
import {
  useDeleteHealthRecord,
  useGetHealthRecordsByPetAndCategory,
  useUpdateHealthRecord,
} from '@/composables/useHealthRecords'
import { useGetPet } from '@/composables/usePets'
import { useCreateVaccineApplication } from '@/composables/useVaccineApplications'
import { HealthCatalogCategory } from '@/constants/healthRecord'
import { PER_PAGE_DEFAULT } from '@/constants/pagination'
import type { HealthRecord } from '@/types'
import { IconVaccine } from '@tabler/icons-vue'
import { computed, ref, type Ref } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const petId = computed(() => String(route.params.id))

const page = ref(1)
const perPage = ref(PER_PAGE_DEFAULT)
const category = ref(HealthCatalogCategory.Vaccine)

const { data: pet } = useGetPet(petId.value)

const { data, isLoading, isError, refresh } = useGetHealthRecordsByPetAndCategory(
  petId as Ref<string>,
  category as Ref<string>,
  page,
  perPage,
)

const records = computed(() => data.value?.data ?? [])
const total = computed(() => data.value?.total ?? 0)
const totalPages = computed(() => data.value?.total_pages ?? 0)

const showVaccineModal = ref(false)
const showConfirmModal = ref(false)
const showEditModal = ref(false)
const showApplicationModal = ref(false)
const recordToDelete = ref<HealthRecord | null>(null)
const recordToEdit = ref<HealthRecord | null>(null)
const healthRecordToApply = ref<HealthRecord | null>(null)
const deletingId = ref<string | null>(null)

const deleteRecord = useDeleteHealthRecord()
const updateRecord = useUpdateHealthRecord()
const createApplication = useCreateVaccineApplication()

function openCreate() {
  showVaccineModal.value = true
}

function openEdit(record: HealthRecord) {
  recordToEdit.value = record
  showEditModal.value = true
}

function openApplicationModal(record: HealthRecord) {
  healthRecordToApply.value = record
  showApplicationModal.value = true
}

function openDeleteConfirm(record: HealthRecord) {
  recordToDelete.value = record
  showConfirmModal.value = true
}

async function handleDeleteConfirm() {
  if (!recordToDelete.value) return
  deletingId.value = recordToDelete.value.id
  try {
    await deleteRecord.mutateAsync({ id: recordToDelete.value.id, petId: petId.value })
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
      title="Carnet de Vacunación"
      :icon="IconVaccine"
      :total="total"
      :total-pages="totalPages"
      :loading="isLoading"
      :error="isError"
      :empty="records.length === 0"
      empty-text="No hay vacunas registradas"
      empty-action-label="Aplicar primera vacuna"
      @refresh="refresh"
      @create="openCreate"
    >
      <HealthRecordCard
        v-for="record in records"
        :key="record.id"
        :record="record"
        category="vaccine"
        :applying="createApplication.isPending.value"
        :updating="updateRecord.isPending.value"
        :deleting="deletingId === record.id || deleteRecord.isPending.value"
        @apply="openApplicationModal"
        @edit="openEdit"
        @delete="openDeleteConfirm"
      />
    </HealthListPanel>

    <!-- Modal registrar vacuna -->
    <HealthRecordCreateModal
      v-if="showVaccineModal"
      :pet-id="petId"
      :pet-species="pet?.species ?? 'dog'"
      category="vaccine"
      @close="showVaccineModal = false"
    />

    <!-- Modal confirmar eliminación -->
    <ConfirmDeleteModal
      v-model="showConfirmModal"
      :record-name="recordToDelete?.name ?? ''"
      record-type="vaccine"
      :deleting="deleteRecord.isPending.value"
      @confirm="handleDeleteConfirm"
    />

    <!-- Modal editar registro -->
    <HealthRecordEditModal
      v-if="showEditModal && recordToEdit"
      :record-id="recordToEdit.id"
      category="vaccine"
      @close="showEditModal = false; recordToEdit = null"
      @updated="refresh"
    />

    <!-- Modal aplicar dosis -->
    <VaccineApplicationModal
      v-if="showApplicationModal && healthRecordToApply"
      :health-record-id="healthRecordToApply.id"
      category="vaccine"
      @close="showApplicationModal = false; healthRecordToApply = null"
      @applied="refresh"
    />
  </div>
</template>

<style scoped>
.tab-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
</style>
