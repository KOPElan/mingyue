<template>
  <MyWindowModal
    v-if="currentApp && !portal.isMobile"
    open
    v-model:maximized="portal.modalMaximized"
    :title="t(currentApp.titleKey)"
    :z-index="portalLayers.app"
    :bottom-inset="reclaimDockSpace ? 'var(--app-dock-inset, 5.5rem)' : undefined"
    :min-height="reclaimDockSpace ? 'var(--app-window-height, 500px)' : undefined"
    :labels="{
      refresh: t('common.refresh'),
      fullscreen: t('window.fullscreenTitle'),
      maximize: t('window.maximize'),
      restore: t('window.restore'),
      close: t('window.close'),
    }"
    :flex-content="isFlexApp"
    :close-on-backdrop="currentApp.path === '/apps/all'"
    :close-on-esc="false"
    @update:open="portal.closeModalApp()"
    @fullscreen="openFullscreenPage"
  >
    <template #icon>
      <AppIcon :icon="currentApp.icon" :accent="currentApp.accent" bare />
    </template>
    <Suspense>
      <component :is="currentApp.component" :key="currentApp.path" />
      <template #fallback>
        <div class="flex-1 h-full flex items-center justify-center text-sm text-zinc-400 py-16">
          {{ t('window.loading', { title: t(currentApp.titleKey) }) }}
        </div>
      </template>
    </Suspense>
  </MyWindowModal>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MyWindowModal } from '@mingyue-ui/vue'
import AppIcon from '@/components/AppIcon.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { portalLayers } from '@/utils/portalLayers'
import { getCoreApp } from '@/utils/coreApps'

provide('inAppModal', true)

const { t } = useI18n()
const portal = usePortalStore()
const route = useRoute()
const router = useRouter()
const currentApp = computed(() => getCoreApp(portal.activeModalAppPath))
// Only the preference affects window size. Revealing the Dock by hovering must not resize the app.
const reclaimDockSpace = computed(() => portal.effectiveDockAutoHide && !portal.customizeMode && !portal.modalMaximized)

// 弹窗内任意跳转触发路由变化时自动关闭弹窗，避免目标页在弹窗背后切换
watch(
  () => route.fullPath,
  () => {
    if (portal.activeModalAppPath) {
      portal.closeModalApp({ preserveFilesReturn: route.path === '/apps/files' })
    }
  },
)

// 若视口切换为移动端且当前正打开弹窗应用，自动转为全屏页面
watch(
  () => [portal.isMobile, portal.activeModalAppPath] as const,
  ([mobile, modalPath]) => {
    if (mobile && modalPath) {
      portal.closeModalApp()
      void router.push(modalPath)
    }
  },
)

// Anydrop、Notes、Terminal、Agents 与 Files 自身内部管理完整滚动区，因此在 Modal 内采用全高 flex 贴合铺满
const isFlexApp = computed(
  () =>
    currentApp.value?.path === '/apps/anydrop' ||
    currentApp.value?.path === '/apps/notes' ||
    currentApp.value?.path === '/apps/terminal' ||
    currentApp.value?.path === '/apps/agents' ||
    currentApp.value?.path === '/apps/files',
)

function openFullscreenPage() {
  const path = currentApp.value?.path
  const isFiles = path === '/apps/files'
  portal.closeModalApp({ preserveFilesReturn: isFiles })
  if (path) {
    if (isFiles && portal.lastOpenedFilesDir) {
      void router.push({ path, query: { path: portal.lastOpenedFilesDir } })
    } else {
      void router.push(path)
    }
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (!currentApp.value || e.defaultPrevented || e.isComposing) return
  // 终端内保留 ESC 键给 vim/TUI 程序，不拦截关闭窗口
  if (e.key === 'Escape' && currentApp.value.path !== '/apps/terminal') {
    portal.closeModalApp()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<style>
@media (min-aspect-ratio: 3/2) {
  .my-modal-backdrop:has(> .my-window-shell) {
    --app-dock-inset: 1.5rem;
    --app-window-height: max(500px, min(92dvh, 80dvh + 4rem));
  }
}
</style>
