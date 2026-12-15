<script setup lang="ts">
import { computed } from 'vue'
import { formatWeight } from '@/utils/formatters'
import { formatDateOnly } from '@/utils/date'
interface WeightPoint {
  id: string
  weight_grams: number
  measured_at: string
}

const props = defineProps<{
  entries: WeightPoint[]
}>()

const WIDTH = 640
const HEIGHT = 240
const PADDING = { top: 24, right: 24, bottom: 36, left: 64 }

const chartWidth = WIDTH - PADDING.left - PADDING.right
const chartHeight = HEIGHT - PADDING.top - PADDING.bottom

const points = computed(() => {
  const list = props.entries
  if (list.length === 0) return []

  const weights = list.map((e) => e.weight_grams)
  const min = Math.min(...weights)
  const max = Math.max(...weights)
  const range = max - min || Math.max(max * 0.1, 1)
  const lower = min - range * 0.15
  const upper = max + range * 0.15
  const span = upper - lower || 1

  return list.map((entry, index) => {
    const x =
      list.length === 1
        ? PADDING.left + chartWidth / 2
        : PADDING.left + (index / (list.length - 1)) * chartWidth
    const y = PADDING.top + chartHeight - ((entry.weight_grams - lower) / span) * chartHeight
    return { entry, x, y }
  })
})

const polylinePoints = computed(() =>
  points.value.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' '),
)

const yTicks = computed(() => {
  if (props.entries.length === 0) return []
  const weights = props.entries.map((e) => e.weight_grams)
  const min = Math.min(...weights)
  const max = Math.max(...weights)
  const range = max - min || 1
  const lower = min - range * 0.15
  const upper = max + range * 0.15
  return [0, 0.5, 1].map((ratio) => ({
    y: PADDING.top + chartHeight - ratio * chartHeight,
    label: formatWeight(Math.round(lower + (upper - lower) * ratio)),
  }))
})

const xLabels = computed(() => {
  const list = props.entries
  if (list.length === 0) return []
  const indices = new Set<number>()
  indices.add(0)
  indices.add(list.length - 1)
  if (list.length > 2) indices.add(Math.floor((list.length - 1) / 2))
  return [...indices].sort((a, b) => a - b).map((index) => ({
    x: points.value[index]?.x ?? 0,
    label: formatDateOnly(list[index]?.measured_at),
  }))
})

const ariaLabel = computed(() => {
  if (props.entries.length === 0) return 'Sin mediciones de peso'
  const latest = props.entries[props.entries.length - 1]
  return `Gráfica de peso con ${props.entries.length} mediciones. Último peso: ${formatWeight(latest?.weight_grams ?? 0)}`
})
</script>

<template>
  <div class="weight-chart">
    <svg
      v-if="entries.length > 0"
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      role="img"
      :aria-label="ariaLabel"
      class="chart-svg"
    >
      <title>{{ ariaLabel }}</title>
      <!-- Grid + etiquetas Y -->
      <g v-for="tick in yTicks" :key="tick.y">
        <line
          :x1="PADDING.left"
          :x2="WIDTH - PADDING.right"
          :y1="tick.y"
          :y2="tick.y"
          class="grid-line"
        />
        <text :x="PADDING.left - 10" :y="tick.y + 4" text-anchor="end" class="axis-label">
          {{ tick.label }}
        </text>
      </g>

      <!-- Área y línea -->
      <polyline
        v-if="points.length > 1"
        :points="polylinePoints"
        fill="none"
        class="line"
      />

      <!-- Puntos -->
      <g v-for="p in points" :key="p.entry.id">
        <circle :cx="p.x" :cy="p.y" r="4.5" class="dot">
          <title>
            {{ formatDateOnly(p.entry.measured_at) }}: {{ formatWeight(p.entry.weight_grams) }}
          </title>
        </circle>
        <text
          v-if="p === points[points.length - 1]"
          :x="p.x"
          :y="p.y - 12"
          text-anchor="middle"
          class="point-label"
        >
          {{ formatWeight(p.entry.weight_grams) }}
        </text>
      </g>

      <!-- Etiquetas X -->
      <text
        v-for="label in xLabels"
        :key="`${label.x}-${label.label}`"
        :x="label.x"
        :y="HEIGHT - 10"
        text-anchor="middle"
        class="axis-label"
      >
        {{ label.label }}
      </text>
    </svg>
    <p v-else class="chart-empty">Aún no hay mediciones para graficar.</p>
  </div>
</template>

<style scoped>
.weight-chart {
  width: 100%;
  background: var(--color-bg-alt);
  border: 1px solid var(--color-border-light);
  border-radius: var(--radius-lg);
  padding: var(--space-3);
}

.chart-svg {
  width: 100%;
  height: auto;
  display: block;
  overflow: visible;
}

.grid-line {
  stroke: var(--color-border-light);
  stroke-width: 1;
  stroke-dasharray: 4 4;
}

.axis-label {
  fill: var(--color-text-tertiary);
  font-size: 11px;
}

.line {
  stroke: var(--color-accent);
  stroke-width: 3;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.dot {
  fill: var(--color-surface);
  stroke: var(--color-accent);
  stroke-width: 3;
}

.point-label {
  fill: var(--color-text-primary);
  font-size: 12px;
  font-weight: 600;
}

.chart-empty {
  margin: 0;
  padding: var(--space-8);
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}
</style>
