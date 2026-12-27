<template>
  <MySparkline
    :values="values"
    :secondary="secondary"
    :max="max"
    :color="color"
    :secondary-color="secondaryColor"
    :height="height"
    :show-grid="showGrid"
  />
</template>

<script setup lang="ts">
import { MySparkline } from '@mingyue-ui/vue'

withDefaults(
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
</script>
