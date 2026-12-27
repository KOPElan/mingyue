<template>
  <MyHeaderPortal :position="position">
    <slot />
  </MyHeaderPortal>
</template>

<script setup lang="ts">
import { MyHeaderPortal } from '@mingyue-ui/vue'

withDefaults(
  defineProps<{
    position?: 'actions' | 'center'
  }>(),
  { position: 'actions' },
)
</script>
