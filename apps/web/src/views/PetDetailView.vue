<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import {
  IconArrowLeft,
  IconCalendarEvent,
  IconFileCertificate,
  IconFileDownload,
  IconFileText,
  IconHeartbeat,
  IconPaw,
  IconPill,
  IconScale,
  IconStethoscope,
  IconVaccine,
} from '@tabler/icons-vue'
import ActionMenu from '@/components/ui/ActionMenu.vue'
import PetIdentityCard from '@/components/pets/PetIdentityCard.vue'
import PetProfileCard from '@/components/pets/PetProfileCard.vue'
import PetFormModal from '@/components/pets/PetFormModal.vue'
import ConfirmDeleteModal from '@/components/pets/ConfirmDeleteModal.vue'
import { useGetPet, useDeletePet } from '@/composables/usePets'

const route = useRoute()
const id = String(route.params.id)
const showEditModal = ref(false)
const showConfirmDelete = ref(false)

const { data: pet, isLoading, isError } = useGetPet(id)
const deletePet = useDeletePet()

function openDeleteConfirm() {
  showConfirmDelete.value = true
}

async function handleDelete() {
  await deletePet.mutateAsync(id)
  showConfirmDelete.value = false
  window.location.href = '/pets'
}

const TABS = [
  { label: 'Vacunas', name: 'pet-detail-vaccines', icon: IconVaccine, dividerBefore: false },
  { label: 'Desparasitación', name: 'pet-detail-deworming', icon: IconPill, dividerBefore: false },
  { label: 'Exámenes', name: 'pet-detail-exams', icon: IconStethoscope, dividerBefore: false },
  { label: 'Medicamentos', name: 'pet-detail-medications', icon: IconHeartbeat, dividerBefore: false },
  { label: 'Peso', name: 'pet-detail-weight', icon: IconScale, dividerBefore: true },
  { label: 'Rutina', name: 'pet-detail-routine', icon: IconCalendarEvent, dividerBefore: false },
]
</script>

<template>
  <div class="pet-detail">
    <!-- Back nav -->
    <RouterLink to="/pets" class="back-link">
      <IconArrowLeft :size="16" :stroke-width="2.5" />
      Volver a mascotas
    </RouterLink>

    <!-- Loading -->
    <div v-if="isLoading" class="feedback-state">
      <div class="spinner" />
      <p>Cargando…</p>
    </div>

    <!-- Error / not found -->
    <div v-else-if="isError || !pet" class="feedback-state feedback-state--error">
      <IconPaw :size="40" :stroke-width="1.5" />
      <p>Mascota no encontrada.</p>
      <RouterLink to="/pets" class="btn-back">Volver al listado</RouterLink>
    </div>

    <template v-else>
      <div class="detail-layout">
        <!-- Columna izquierda: identidad + ficha médica -->
        <div class="sidebar-column">
          <div class="identity-area">
            <PetIdentityCard
              :pet="pet"
              @edit="showEditModal = true"
              @delete="openDeleteConfirm"
            />
          </div>

          <div class="profile-area">
            <PetProfileCard :pet="pet" @edit="showEditModal = true" />
          </div>
        </div>

        <!-- Columna derecha: salud -->
        <div class="health-card">
          <div class="card-strip" :class="`strip--${pet.species}`" />

          <div class="health-card-content">
            <div class="health-header">
              <h2 class="health-title">Salud de {{ pet.name }}</h2>
              <ActionMenu
                label="Documentos de la mascota"
                text="Documentos"
                :icon="IconFileDownload"
                align="right"
              >
                <template #default="{ close }">
                  <RouterLink
                    :to="{ name: 'report-pet', params: { petId: id }, query: { from: 'pet' } }"
                    class="menu-item"
                    role="menuitem"
                    @click="close"
                  >
                    <IconFileText :size="16" :stroke-width="1.75" aria-hidden="true" />
                    Informe de salud
                  </RouterLink>
                  <RouterLink
                    :to="{ name: 'report-pet-certificate', params: { petId: id } }"
                    class="menu-item"
                    role="menuitem"
                    @click="close"
                  >
                    <IconFileCertificate :size="16" :stroke-width="1.75" aria-hidden="true" />
                    Certificado de vacunación
                  </RouterLink>
                  <RouterLink
                    :to="{ name: 'pet-emergency-card', params: { id } }"
                    class="menu-item"
                    role="menuitem"
                    @click="close"
                  >
                    <IconHeartbeat :size="16" :stroke-width="1.75" aria-hidden="true" />
                    Ficha de emergencia
                  </RouterLink>
                </template>
              </ActionMenu>
            </div>

            <nav class="health-tabs" aria-label="Secciones de salud">
              <RouterLink
                v-for="tab in TABS"
                :key="tab.name"
                :to="{ name: tab.name, params: { id } }"
                class="health-tab"
                :class="{
                  'health-tab--active': route.name === tab.name,
                  'health-tab--divider': tab.dividerBefore,
                }"
                :aria-current="route.name === tab.name ? 'page' : undefined"
              >
                <component :is="tab.icon" :size="16" :stroke-width="1.75" aria-hidden="true" />
                <span>{{ tab.label }}</span>
              </RouterLink>
            </nav>

            <div class="tab-content">
              <RouterView />
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Edit modal -->
    <PetFormModal
      v-if="pet"
      v-model="showEditModal"
      mode="edit"
      :pet="pet ?? null"
    />

    <!-- Delete confirmation modal -->
    <ConfirmDeleteModal
      v-model="showConfirmDelete"
      :pet="pet ?? null"
      :deleting="deletePet.isPending.value"
      @confirm="handleDelete"
    />
  </div>
</template>

<style scoped>
.pet-detail {
  width: 100%;
  padding: var(--space-8) var(--space-10);
  display: flex;
  flex-direction: column;
  gap: var(--space-6);
}

@media (max-width: 768px) {
  .pet-detail {
    padding: var(--space-5) var(--space-4);
    gap: var(--space-4);
  }
}

/* ── Back link ───────────────────────── */
.back-link {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-decoration: none;
  transition: color var(--transition-fast);
  width: fit-content;
}
.back-link:hover {
  color: var(--color-accent);
}

/* ── Layout ──────────────────────────── */
.detail-layout {
  display: flex;
  align-items: flex-start;
  gap: var(--space-5);
  width: 100%;
  min-width: 0;
}

.sidebar-column {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  width: 340px;
  flex-shrink: 0;
  min-width: 0;
}

.identity-area,
.profile-area {
  width: 100%;
  min-width: 0;
}

@media (max-width: 900px) {
  .detail-layout {
    flex-direction: column;
    gap: var(--space-4);
  }

  /* En móvil: Identidad → Salud → Ficha médica */
  .sidebar-column {
    display: contents;
  }

  .identity-area {
    order: 1;
  }

  .health-card {
    order: 2;
  }

  .profile-area {
    order: 3;
  }
}

/* ── Health card ─────────────────────── */
.health-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  overflow: hidden;
  box-shadow: var(--shadow-sm);
  flex: 1;
  min-width: 0;
  align-self: flex-start;
}

@media (max-width: 900px) {
  .health-card {
    width: 100%;
    flex: none;
  }
}

.card-strip {
  height: 4px;
  width: 100%;
}
.strip--dog    { background: linear-gradient(90deg, #f59e0b, #fbbf24); }
.strip--cat    { background: linear-gradient(90deg, #8b5cf6, #a78bfa); }
.strip--bird   { background: linear-gradient(90deg, #06b6d4, #22d3ee); }
.strip--rabbit { background: linear-gradient(90deg, #ec4899, #f472b6); }
.strip--fish   { background: linear-gradient(90deg, #3b82f6, #60a5fa); }
.strip--other  { background: linear-gradient(90deg, var(--color-accent), var(--color-accent-muted)); }

.health-card-content {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-6);
}

@media (max-width: 768px) {
  .health-card-content {
    padding: var(--space-4);
  }
}

.health-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-3);
  flex-wrap: wrap;
}

.health-title {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.2;
  min-width: 0;
}

/* ── Tabs de salud ───────────────────── */
.health-tabs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-light);
}

.health-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 9px 10px;
  margin-bottom: -1px;
  border-bottom: 2px solid transparent;
  border-radius: var(--radius-sm) var(--radius-sm) 0 0;
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-tertiary);
  text-decoration: none;
  white-space: nowrap;
  transition:
    color var(--transition-fast),
    background var(--transition-fast),
    border-color var(--transition-fast);
}

.health-tab:hover:not(.health-tab--active) {
  color: var(--color-text-primary);
  background: var(--color-bg-alt);
}

.health-tab--active {
  color: var(--color-accent-dark);
  border-bottom-color: var(--color-accent);
}

.health-tab--divider {
  margin-left: var(--space-2);
}

@media (max-width: 640px) {
  .health-tabs {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--space-2);
    border-bottom: none;
  }

  .health-tab {
    justify-content: flex-start;
    min-height: 44px;
    margin: 0;
    padding: 8px 10px;
    border: 1px solid var(--color-border-light);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    font-size: var(--text-xs);
    white-space: normal;
  }

  .health-tab--active {
    border-color: var(--color-accent-muted);
    background: var(--color-accent-light);
    color: var(--color-accent-dark);
  }

  .health-tab--divider {
    margin-left: 0;
  }
}

.tab-content {
  min-width: 0;
}

/* ── Feedback states ─────────────────── */
.feedback-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-16);
  color: var(--color-text-tertiary);
  text-align: center;
}
.feedback-state--error {
  color: var(--color-error);
}

.btn-back {
  padding: var(--space-2) var(--space-5);
  background: var(--color-accent);
  color: var(--color-text-on-accent);
  border-radius: var(--radius-md);
  font-size: var(--text-sm);
  font-weight: 600;
  text-decoration: none;
  transition: background var(--transition-fast);
}
.btn-back:hover { background: var(--color-accent-hover); }

/* ── Spinner ─────────────────────────── */
.spinner {
  width: 32px;
  height: 32px;
  border: 3px solid var(--color-border-light);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
