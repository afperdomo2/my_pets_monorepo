<script setup lang="ts">
import { computed } from 'vue'
import {
  IconDotsVertical,
  IconEdit,
  IconGenderAgender,
  IconGenderFemale,
  IconGenderMale,
  IconId,
  IconPalette,
  IconPill,
  IconShieldCheck,
  IconTrash,
} from '@tabler/icons-vue'
import ActionButton from '@/components/ui/ActionButton.vue'
import ActionMenu from '@/components/ui/ActionMenu.vue'
import { getSpeciesLabel } from '@/constants/species'
import { getPetSexLabel } from '@/constants/petProfile'
import { getPetColorSwatches } from '@/constants/petColors'
import { calcAge, formatAge, formatWeight, isBirthdayToday, lifeStageLabel } from '@/utils/pet'
import { formatDateOnly } from '@/utils/date'
import type { Pet } from '@/types/pet'

const props = defineProps<{
  pet: Pet
}>()

const emit = defineEmits<{
  edit: []
  delete: []
}>()

const SPECIES_EMOJI: Record<string, string> = {
  dog: '🐕',
  cat: '🐈',
  bird: '🦜',
  rabbit: '🐇',
  fish: '🐠',
  other: '🐾',
}

const emoji = computed(() => SPECIES_EMOJI[props.pet.species] ?? '🐾')
const speciesLabel = computed(() => getSpeciesLabel(props.pet.species))
const ageText = computed(() => formatAge(calcAge(props.pet.birth_date)))
const isBirthday = computed(
  () => props.pet.birth_date_exact && isBirthdayToday(props.pet.birth_date),
)

const sexIcon = computed(() => {
  switch (props.pet.sex) {
    case 'male':
      return IconGenderMale
    case 'female':
      return IconGenderFemale
    case 'unknown':
      return IconGenderAgender
    default:
      return null
  }
})

const colorSwatches = computed(() => getPetColorSwatches(props.pet.color))
const hasMeta = computed(() =>
  Boolean(props.pet.sex || props.pet.color || props.pet.sterilized || props.pet.microchip_number),
)

const microchipTitle = computed(() => {
  if (!props.pet.microchip_number) return ''
  const date = props.pet.microchip_date
    ? ` (${formatDateOnly(props.pet.microchip_date)})`
    : ''
  return `Microchip: ${props.pet.microchip_number}${date}`
})
</script>

<template>
  <article class="identity-card">
    <div class="card-strip" :class="`strip--${pet.species}`" />

    <div class="identity-content">
      <div class="identity-head">
        <div class="species-avatar" :class="`avatar--${pet.species}`">
          <span class="species-emoji" aria-hidden="true">{{ emoji }}</span>
        </div>
        <div class="identity-title">
          <div class="name-row">
            <h1 class="pet-name">{{ pet.name }}</h1>
            <span v-if="isBirthday" class="birthday-icon" title="Cumpleaños hoy" aria-label="Cumpleaños hoy">🎂</span>
          </div>
          <div class="badges">
            <span class="badge badge--species">{{ speciesLabel }}</span>
            <span v-if="pet.breed" class="badge badge--breed">{{ pet.breed }}</span>
          </div>
        </div>
      </div>

      <dl class="quick-stats">
        <div class="quick-stat">
          <dt>{{ pet.birth_date_exact ? 'Edad' : 'Edad estimada' }}</dt>
          <dd>{{ ageText }}</dd>
        </div>
        <div v-if="pet.weight_grams !== null" class="quick-stat">
          <dt>Peso</dt>
          <dd>{{ formatWeight(pet.weight_grams) }}</dd>
        </div>
        <div v-if="pet.life_stage" class="quick-stat">
          <dt>Etapa</dt>
          <dd>
            <span class="stage-pill">
              <IconPill :size="13" :stroke-width="1.75" aria-hidden="true" />
              {{ lifeStageLabel(pet.life_stage) }}
            </span>
          </dd>
        </div>
      </dl>

      <ul v-if="hasMeta" class="meta-list">
        <li v-if="sexIcon" class="meta-item" :title="`Sexo: ${getPetSexLabel(pet.sex)}`">
          <span class="meta-icon" aria-hidden="true">
            <component :is="sexIcon" :size="16" :stroke-width="1.75" />
          </span>
          <span>{{ getPetSexLabel(pet.sex) }}</span>
        </li>

        <li v-if="pet.color" class="meta-item meta-item--wide">
          <span class="color-swatches" aria-hidden="true">
            <template v-if="colorSwatches.length > 0">
              <span
                v-for="swatch in colorSwatches"
                :key="swatch.value"
                class="color-dot"
                :style="{ background: swatch.swatch }"
              />
            </template>
            <span v-else class="meta-icon">
              <IconPalette :size="15" :stroke-width="1.75" />
            </span>
          </span>
          <span><span class="sr-only">Color: </span>{{ pet.color }}</span>
        </li>

        <li v-if="pet.sterilized" class="meta-item">
          <span class="meta-icon" aria-hidden="true">
            <IconShieldCheck :size="16" :stroke-width="1.75" />
          </span>
          <span>Esterilizado</span>
        </li>

        <li v-if="pet.microchip_number" class="meta-item" :title="microchipTitle">
          <span class="meta-icon" aria-hidden="true">
            <IconId :size="16" :stroke-width="1.75" />
          </span>
          <span class="meta-microchip">
            <span class="sr-only">Microchip: </span>{{ pet.microchip_number }}
          </span>
        </li>
      </ul>

      <div class="identity-actions">
        <ActionButton class="edit-btn" variant="subtle" size="md" @click="emit('edit')">
          <IconEdit :size="15" :stroke-width="2" aria-hidden="true" />
          Editar
        </ActionButton>
        <ActionMenu label="Más acciones de la mascota" :icon="IconDotsVertical" icon-only variant="ghost">
          <template #default="{ close }">
            <button
              type="button"
              class="menu-item menu-item--danger"
              role="menuitem"
              @click="close(); emit('delete')"
            >
              <IconTrash :size="16" :stroke-width="1.75" aria-hidden="true" />
              Eliminar mascota
            </button>
          </template>
        </ActionMenu>
      </div>
    </div>
  </article>
</template>

<style scoped>
.identity-card {
  position: relative;
  z-index: 2;
  background: var(--color-surface);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-xl);
  overflow: visible;
  box-shadow: var(--shadow-sm);
  width: 100%;
}

.card-strip {
  height: 4px;
  width: 100%;
  border-radius: var(--radius-xl) var(--radius-xl) 0 0;
}
.strip--dog    { background: linear-gradient(90deg, #f59e0b, #fbbf24); }
.strip--cat    { background: linear-gradient(90deg, #8b5cf6, #a78bfa); }
.strip--bird   { background: linear-gradient(90deg, #06b6d4, #22d3ee); }
.strip--rabbit { background: linear-gradient(90deg, #ec4899, #f472b6); }
.strip--fish   { background: linear-gradient(90deg, #3b82f6, #60a5fa); }
.strip--other  { background: linear-gradient(90deg, var(--color-accent), var(--color-accent-muted)); }

.identity-content {
  padding: var(--space-5);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.identity-head {
  display: flex;
  align-items: center;
  gap: var(--space-4);
}

.species-avatar {
  width: 64px;
  height: 64px;
  border-radius: var(--radius-lg);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.avatar--dog    { background: var(--color-species-dog-bg); }
.avatar--cat    { background: var(--color-species-cat-bg); }
.avatar--bird   { background: var(--color-species-bird-bg); }
.avatar--rabbit { background: var(--color-species-rabbit-bg); }
.avatar--fish   { background: var(--color-species-fish-bg); }
.avatar--other  { background: var(--color-accent-light); }
.species-emoji { font-size: 2.2rem; line-height: 1; }

.identity-title {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.name-row {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.pet-name {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-2xl);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.15;
  overflow-wrap: anywhere;
}

.birthday-icon {
  font-size: 1.35rem;
  line-height: 1;
  flex-shrink: 0;
}

.badges {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-1);
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px var(--space-2);
  border-radius: var(--radius-full);
  font-size: var(--text-xs);
  font-weight: 600;
}
.badge--species {
  background: var(--color-accent-light);
  color: var(--color-accent-dark);
}
.badge--breed {
  background: var(--color-bg-alt);
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border-light);
}

.quick-stats {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-3) var(--space-5);
  padding: var(--space-3) 0;
  border-top: 1px solid var(--color-border-light);
  border-bottom: 1px solid var(--color-border-light);
}

.quick-stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.quick-stat dt {
  font-size: var(--text-xs);
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-text-tertiary);
}

.quick-stat dd {
  margin: 0;
  font-family: var(--font-display);
  font-size: var(--text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}

.stage-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-family: var(--font-body);
  font-size: var(--text-xs);
  font-weight: 600;
  color: var(--color-text-secondary);
  background: var(--color-bg-alt);
  border-radius: var(--radius-full);
  padding: 2px var(--space-2);
}

.meta-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-2);
}

.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  padding: 3px 9px;
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-full);
  background: var(--color-surface);
  font-size: var(--text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}

.meta-item--wide {
  max-width: 100%;
}

.meta-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-tertiary);
  flex-shrink: 0;
}

.color-swatches {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex-shrink: 0;
}

.color-dot {
  width: 13px;
  height: 13px;
  border-radius: 50%;
  border: 1px solid var(--color-border);
  flex-shrink: 0;
}

.meta-microchip {
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.identity-actions {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding-top: var(--space-1);
}

.edit-btn {
  flex: 1;
}
</style>
