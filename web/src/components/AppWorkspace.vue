<template>
  <MySplitLayout class="app-workspace my-panel flex-1 rounded-2xl">
    <template #left>
      <MySidebar
        v-model:mobile-open="mobileOpen"
        class="data-[open=false]:shadow-none"
        :collapsed="compact"
        collapsed-width="60px"
        width="var(--workspace-rail-width)"
        drawer-below="48rem"
        @breakpoint="$emit('breakpoint')"
      >
        <slot name="sidebar" />
      </MySidebar>
    </template>
    <slot />
  </MySplitLayout>
</template>

<script setup lang="ts">
import { MySidebar, MySplitLayout } from '@mingyue-ui/vue'

defineProps<{ compact: boolean; desktopWidth: string }>()
const mobileOpen = defineModel<boolean>('mobileOpen', { required: true })
defineEmits<{ breakpoint: [] }>()
</script>

<style scoped>
.app-workspace {
  --workspace-rail-width: 14rem;
}

@media (min-width: 64rem) {
  .app-workspace {
    --workspace-rail-width: v-bind(desktopWidth);
  }
}
</style>
