<template>
  <MyTooltip v-if="state" :anchor="state.anchor" :delay="state.delay" :content="state.label"
    :subtitle="state.subtitle" :badge="state.badge" placement="right" :offset="10" />
</template>

<script setup lang="ts">
import { MyTooltip } from '@mingyue-ui/vue'
import type { SidebarHoverPayload } from '@/composables/useCollapsibleSidebar'

defineProps<{ state: (SidebarHoverPayload & { anchor: HTMLElement; delay: number }) | null }>()
</script>
