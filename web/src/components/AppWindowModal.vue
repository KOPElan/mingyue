<template>
  <Transition name="app-win">
    <div
      v-if="currentApp && !portal.isMobile"
      class="app-modal-backdrop fixed inset-0 z-30 flex items-center justify-center px-3 sm:px-5 pt-4 bg-black/40"
      :class="maximized ? 'pb-3.5' : 'pb-24'"
      @click.self="onBackdropClick"
    >
      <div
        class="my-window-shell app-window-shell app-canvas-shell rounded-[24px] relative flex flex-col overflow-hidden transition-[width,height] duration-200"
        :class="
          maximized
            ? 'w-[98vw] max-w-none h-[calc(100vh-28px)]'
            : 'w-[94vw] max-w-6xl h-[80vh] min-h-[540px]'
        "
      >
        <!-- 窗口底层毛玻璃背景（与悬浮顶栏同级 sibling，避免嵌套 backdrop-filter） -->
        <div
          class="my-window-glass-bg pointer-events-none absolute inset-0 rounded-[inherit] z-0"
          aria-hidden="true"
        />

        <!-- 顶部柔和渐隐遮罩（位于悬浮液态玻璃胶囊下方，避免滚动文字硬切） -->
        <div
          class="my-window-top-scrim pointer-events-none absolute top-0 inset-x-0 h-[66px] z-20"
          aria-hidden="true"
        />

        <!-- 悬浮液态玻璃胶囊顶栏（内容在顶栏下方滚动穿越） -->
        <MyNavbar
          variant="split"
          :sticky="false"
          :container="false"
          :title="t(currentApp.titleKey)"
          class="absolute top-3 left-3.5 right-3.5 sm:left-4 sm:right-4 z-30 pointer-events-none select-none [&_.my-navbar-segment]:pointer-events-auto [&_.my-navbar-center>*]:pointer-events-auto"
        >
          <template #icon>
            <AppIcon :icon="currentApp.icon" :accent="currentApp.accent" bare />
          </template>

          <template #center>
            <div
              :id="centerTargetId"
              class="w-full flex items-center justify-center min-w-0 px-1 pointer-events-none [&>*]:pointer-events-auto"
            />
          </template>

          <template #actions>
            <AppHeaderActions target="modal" />
            <button
              type="button"
              class="my-btn"
              data-variant="ghost"
              data-size="icon-sm"
              :title="t('window.fullscreenTitle')"
              :aria-label="t('window.fullscreenTitle')"
              @click="openFullscreenPage"
            >
              <ExternalLink class="w-3.5 h-3.5" />
            </button>

            <button
              type="button"
              class="my-btn"
              data-variant="ghost"
              data-size="icon-sm"
              :title="maximized ? t('window.restore') : t('window.maximize')"
              @click="maximized = !maximized"
            >
              <Minimize2 v-if="maximized" class="w-3.5 h-3.5" />
              <Maximize2 v-else class="w-3.5 h-3.5" />
            </button>

            <button
              type="button"
              class="my-btn hover:!bg-rose-500/20 hover:!text-rose-400"
              data-variant="ghost"
              data-size="icon-sm"
              :title="t('window.close')"
              @click="closeWindow"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </template>
        </MyNavbar>

        <!-- 应用主体纯净实心画布（向上延伸至悬浮顶栏下方） -->
        <div
          class="relative z-10 flex-1 min-h-0 px-4 sm:px-5 pt-[68px]"
          :class="isFlexApp ? 'overflow-hidden flex flex-col pb-4' : 'overflow-y-auto pb-5'"
        >
          <Suspense>
            <component :is="currentApp.component" :key="currentApp.path" />
            <template #fallback>
              <div class="flex-1 h-full flex items-center justify-center text-sm text-zinc-400 py-16">
                {{ t('window.loading', { title: t(currentApp.titleKey) }) }}
              </div>
            </template>
          </Suspense>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, watch } from 'vue'
import { ExternalLink, Maximize2, Minimize2, X } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { MyNavbar } from '@mingyue-ui/vue'
import AppHeaderActions from '@/components/AppHeaderActions.vue'
import AppIcon from '@/components/AppIcon.vue'
import { getAppHeaderCenterTargetId } from '@/composables/useAppHeader'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { getCoreApp } from '@/utils/coreApps'

provide('inAppModal', true)
provide('myInAppModal', true)
const centerTargetId = getAppHeaderCenterTargetId('modal')

const { t } = useI18n()
const portal = usePortalStore()
const route = useRoute()
const router = useRouter()
const maximized = computed({
  get: () => portal.modalMaximized,
  set: (val: boolean) => {
    portal.modalMaximized = val
  },
})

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

function closeWindow() {
  portal.closeModalApp()
}

function onBackdropClick() {
  if (currentApp.value?.path === '/apps/all') {
    closeWindow()
  }
}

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
  if (!currentApp.value) return
  // 终端内保留 ESC 键给 vim/TUI 程序，不拦截关闭窗口
  if (e.key === 'Escape' && currentApp.value.path !== '/apps/terminal') {
    closeWindow()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>
