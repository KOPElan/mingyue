<template>
  <Teleport v-if="ready" :to="selector">
    <slot />
  </Teleport>
</template>

<script setup lang="ts">
import { computed, inject } from 'vue'
import {
  getAppHeaderCenterTargetId,
  getAppHeaderTargetId,
  isAppHeaderTargetMounted,
  type AppHeaderTarget,
} from '@/composables/useAppHeader'

const props = withDefaults(
  defineProps<{
    position?: 'actions' | 'center'
  }>(),
  { position: 'actions' },
)

const inModal = inject<boolean>('inAppModal', false)
const target: AppHeaderTarget = inModal ? 'modal' : 'page'
const selector = computed(() =>
  `#${props.position === 'center' ? getAppHeaderCenterTargetId(target) : getAppHeaderTargetId(target)}`,
)
const ready = computed(() => isAppHeaderTargetMounted(target))
</script>
