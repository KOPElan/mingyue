<template>
  <MySplitLayout class="app-workspace my-panel flex-1 rounded-2xl" :inert="narrow && mobileOpen || undefined">
    <template #left>
      <MyDrawer v-if="narrow" v-model:open="mobileOpen" side="left" width="19rem"
        :title="drawerTitle" :close-label="t('common.close')" :surface-opacity="0.93">
        <div class="workspace-drawer flex flex-col min-h-full">
          <slot name="sidebar" />
        </div>
      </MyDrawer>
      <MySidebar v-else :collapsed="compact" collapsed-width="60px" width="var(--workspace-rail-width)">
        <slot name="sidebar" />
      </MySidebar>
    </template>
    <slot />
  </MySplitLayout>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { MyDrawer, MySidebar, MySplitLayout, useBreakpoint } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

const props = defineProps<{ compact: boolean; desktopWidth: string; drawerTitle: string; drawerBelow?: 'md' | 'lg' }>()
const mobileOpen = defineModel<boolean>('mobileOpen', { required: true })
const emit = defineEmits<{ breakpoint: [] }>()
const { t } = useI18n()
const narrow = useBreakpoint(() => props.drawerBelow ?? 'md')
watch(narrow, () => {
  mobileOpen.value = false
  emit('breakpoint')
})
</script>

<style scoped>
.app-workspace {
  --workspace-rail-width: 14rem;
}
.workspace-drawer :deep(.my-nav-item) {
  min-height: var(--my-touch-size);
}
@media (min-width: 64rem) {
  .app-workspace {
    --workspace-rail-width: v-bind(desktopWidth);
  }
}
</style>
