<template>
  <svg
    :viewBox="`0 0 ${width} ${height}`"
    preserveAspectRatio="none"
    class="w-full overflow-visible block"
    :style="{ height: `${height}px` }"
  >
    <defs>
      <linearGradient :id="gradId1" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" :stop-color="color" stop-opacity="0.32" />
        <stop offset="100%" :stop-color="color" stop-opacity="0.02" />
      </linearGradient>
      <linearGradient v-if="secondary && secondary.length > 0" :id="gradId2" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" :stop-color="secondaryColor" stop-opacity="0.24" />
        <stop offset="100%" :stop-color="secondaryColor" stop-opacity="0.02" />
      </linearGradient>
    </defs>

    <!-- Subtle horizontal guide lines -->
    <line
      v-if="showGrid"
      x1="0"
      :y1="height * 0.5"
      :x2="width"
      :y2="height * 0.5"
      stroke="currentColor"
      stroke-opacity="0.08"
      stroke-dasharray="3 3"
    />

    <!-- Secondary series (e.g. TX speed) -->
    <template v-if="secondary && secondary.length > 1">
      <path :d="secondaryAreaPath" :fill="`url(#${gradId2})`" />
      <path
        :d="secondaryLinePath"
        fill="none"
        :stroke="secondaryColor"
        stroke-width="1.5"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </template>

    <!-- Primary series -->
    <template v-if="values.length > 1">
      <path :d="primaryAreaPath" :fill="`url(#${gradId1})`" />
      <path
        :d="primaryLinePath"
        fill="none"
        :stroke="color"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </template>
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'

let chartSeq = 0

const props = withDefaults(
  defineProps<{
    values: number[]
    secondary?: number[]
    max?: number
    color?: string
    secondaryColor?: string
    height?: number
    showGrid?: boolean
  }>(),
  {
    color: '#38bdf8',
    secondaryColor: '#34d399',
    height: 44,
    showGrid: false,
  },
)

const width = 240
const uid = ++chartSeq
const gradId1 = `spark-g1-${uid}`
const gradId2 = `spark-g2-${uid}`

const effectiveMax = computed(() => {
  if (props.max && props.max > 0) return props.max
  const all = [...props.values, ...(props.secondary ?? [])]
  const peak = Math.max(1, ...all)
  return peak * 1.12
})

function buildPaths(series: number[]) {
  if (series.length < 2) return { line: '', area: '' }
  const maxVal = effectiveMax.value
  const padY = 3
  const usableH = Math.max(1, props.height - padY * 2)
  const stepX = width / (series.length - 1)

  const pts = series.map((v, i) => {
    const clamped = Math.max(0, Math.min(maxVal, Number.isFinite(v) ? v : 0))
    const x = i * stepX
    const y = props.height - padY - (clamped / maxVal) * usableH
    return [x, y] as const
  })

  const line = pts
    .map(([x, y], i) => `${i === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`)
    .join(' ')
  const area = `${line} L${width},${props.height} L0,${props.height} Z`
  return { line, area }
}

const primaryPaths = computed(() => buildPaths(props.values))
const secondaryPaths = computed(() => buildPaths(props.secondary ?? []))

const primaryLinePath = computed(() => primaryPaths.value.line)
const primaryAreaPath = computed(() => primaryPaths.value.area)
const secondaryLinePath = computed(() => secondaryPaths.value.line)
const secondaryAreaPath = computed(() => secondaryPaths.value.area)
</script>
