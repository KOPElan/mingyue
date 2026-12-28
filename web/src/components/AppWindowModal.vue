<template>
  <MyWindowModal
    v-if="currentApp && !portal.isMobile"
    open
    v-model:maximized="portal.modalMaximized"
    :title="t(currentApp.titleKey)"
    :flex-content="isFlexApp"
    :close-on-backdrop="currentApp.path === '/apps/all'"
    :close-on-esc="false"
    @update:open="portal.closeModalApp()"
    @fullscreen="openFullscreenPage"
  >
    <template #icon>
      <span ref="windowIcon" class="inline-flex" aria-hidden="true">
        <AppIcon :icon="currentApp.icon" :accent="currentApp.accent" bare />
      </span>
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
import { computed, onMounted, onUnmounted, provide, ref, watch, watchPostEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MyWindowModal, useAppHeaderSlot } from '@mingyue-ui/vue'
import AppIcon from '@/components/AppIcon.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { getCoreApp } from '@/utils/coreApps'

provide('inAppModal', true)

const { t } = useI18n()
const portal = usePortalStore()
const route = useRoute()
const router = useRouter()
const currentApp = computed(() => getCoreApp(portal.activeModalAppPath))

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

// Anydrop、Terminal、Agents 与 Files 自身内部管理完整滚动区，因此在 Modal 内采用全高 flex 贴合铺满
const isFlexApp = computed(
  () =>
    currentApp.value?.path === '/apps/anydrop' ||
    currentApp.value?.path === '/apps/terminal' ||
    currentApp.value?.path === '/apps/agents' ||
    currentApp.value?.path === '/apps/files',
)

// 0.2.4 的内置窗口按钮尚无翻译参数。仅补齐当前实例的标题和可访问名称，
// 不改写窗口行为，也不触碰应用 Teleport 到工具区的自定义按钮。
const windowIcon = ref<HTMLElement | null>(null)
const header = useAppHeaderSlot('modal')
watchPostEffect(() => {
  const shell = windowIcon.value?.closest('.my-window-shell')
  if (!shell || !currentApp.value) return
  shell.setAttribute('aria-label', t(currentApp.value.titleKey))
  const extra = shell.querySelector('#my-app-header-extra-modal')
  if (!extra) return
  const labels = [
    t('window.fullscreenTitle'),
    portal.modalMaximized ? t('window.restore') : t('window.maximize'),
    t('window.close'),
  ]
  const buttons = extra.parentElement?.querySelectorAll(':scope > button')
  if (header.active.value) {
    labels.unshift(header.title.value || header.label.value || t('common.refresh'))
  }
  if (buttons?.length !== labels.length) return
  buttons.forEach((button, i) => {
    button.setAttribute('title', labels[i]!)
    button.setAttribute('aria-label', labels[i]!)
  })
})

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
