<template>
  <!-- FitAddon must see only the drawable area. Keep gutters outside its
       measurement box so a full last row never runs under the status bar. -->
  <div class="terminal-viewport" :ref="el => el && session.attach(el as HTMLElement)" />
</template>

<script setup lang="ts">
import type { TerminalSession } from '@/utils/terminalSession'

defineProps<{ session: TerminalSession }>()
</script>

<style scoped>
.terminal-viewport {
  position: absolute;
  inset: 0.625rem 0.625rem 0.75rem;
  overflow: hidden;
}
</style>
