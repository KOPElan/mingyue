<template>
  <svg
    class="fixed w-0 h-0 overflow-hidden pointer-events-none"
    aria-hidden="true"
  >
    <defs ref="defsRef" />
  </svg>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { registerLiquidDefsRoot } from '@/utils/liquidGlass'

const defsRef = ref<SVGDefsElement | null>(null)

onMounted(() => {
  registerLiquidDefsRoot(defsRef.value)
})

onBeforeUnmount(() => {
  registerLiquidDefsRoot(null)
})
</script>
