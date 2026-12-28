<template>
  <MySplitLayout class="app-workspace my-panel flex-1 rounded-2xl">
    <template #left>
      <MySidebar
        v-if="!narrow || mobileOpen"
        v-model:mobile-open="mobileOpen"
        :drawer="narrow"
        :width="compact && !narrow ? '60px' : 'var(--workspace-rail-width)'"
      >
        <div
          ref="navigation"
          class="flex min-h-0 flex-1 flex-col"
          tabindex="-1"
          @keydown.esc="dismissDrawer"
        >
          <slot name="sidebar" />
        </div>
      </MySidebar>
    </template>
    <div class="relative flex min-h-0 min-w-0 flex-1 flex-col" :inert="drawerOpen || undefined">
      <slot />
    </div>
  </MySplitLayout>
</template>

<script setup lang="ts">
import { MySidebar, MySplitLayout } from '@mingyue-ui/vue'
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'

defineProps<{ compact: boolean; desktopWidth: string }>()
const mobileOpen = defineModel<boolean>('mobileOpen', { required: true })
const emit = defineEmits<{ breakpoint: [] }>()

const media = typeof window !== 'undefined' ? window.matchMedia?.('(width < 48rem)') : undefined
const narrow = ref(media?.matches ?? false)
const drawerOpen = computed(() => narrow.value && mobileOpen.value)
const navigation = ref<HTMLElement>()
let opener: HTMLElement | null = null

function updateLayout(event: MediaQueryListEvent) {
  narrow.value = event.matches
  mobileOpen.value = false
  emit('breakpoint')
}

media?.addEventListener('change', updateLayout)
onUnmounted(() => media?.removeEventListener('change', updateLayout))

// 窗口模式也监听 Escape，抽屉内按键只关闭当前层。
function dismissDrawer(event: KeyboardEvent) {
  if (!drawerOpen.value || event.defaultPrevented) return
  event.stopPropagation()
  mobileOpen.value = false
}

watch(drawerOpen, async (open) => {
  if (open) {
    opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    await nextTick()
    if (drawerOpen.value) navigation.value?.focus({ preventScroll: true })
  } else {
    await nextTick()
    if (narrow.value && document.activeElement === document.body) opener?.focus({ preventScroll: true })
    opener = null
  }
})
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

.app-workspace :deep(.my-sidebar[data-drawer="true"]) {
  max-width: 90%;
  background: var(--my-canvas-bg);
}
</style>
