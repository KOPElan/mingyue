<template>
  <Teleport v-if="ready" :to="selector">
    <slot />
  </Teleport>
</template>

<script setup lang="ts">
import { computed, inject } from 'vue'
import {
  getAppHeaderTargetId,
  isAppHeaderTargetMounted,
  type AppHeaderTarget,
} from '@/composables/useAppHeader'

const inModal = inject<boolean>('inAppModal', false)
const target: AppHeaderTarget = inModal ? 'modal' : 'page'
const selector = computed(() => `#${getAppHeaderTargetId(target)}`)
const ready = computed(() => isAppHeaderTargetMounted(target))
</script>
