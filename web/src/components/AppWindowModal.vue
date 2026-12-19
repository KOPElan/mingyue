<template>
  <Transition
    enter-active-class="transition duration-200 ease-out"
    enter-from-class="opacity-0"
    enter-to-class="opacity-100"
    leave-active-class="transition duration-150 ease-in"
    leave-from-class="opacity-100"
    leave-to-class="opacity-0"
  >
    <div
      v-if="currentApp"
      class="app-modal-backdrop fixed inset-0 z-30 flex items-center justify-center px-3 sm:px-5 pt-4 pb-24 bg-black/55 backdrop-blur-sm"
    >
      <div
        class="fluent-acrylic rounded-2xl border border-white/15 shadow-2xl shadow-black/70 flex flex-col overflow-hidden transition-all duration-200"
        :class="
          maximized
            ? 'w-[98vw] max-w-none h-[calc(100vh-112px)]'
            : 'w-[94vw] max-w-6xl h-[80vh] min-h-[540px]'
        "
      >
        <!-- 毛玻璃应用窗口标题栏 -->
        <header
          class="flex items-center justify-between gap-3 px-4 py-3 bg-black/35 border-b border-white/10 shrink-0 select-none"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <AppIcon :icon="currentApp.icon" :accent="currentApp.accent" size="sm" />
            <div class="min-w-0">
              <h2 class="text-sm font-semibold text-white truncate">{{ currentApp.title }}</h2>
              <p class="text-[11px] text-zinc-400 truncate hidden sm:block">{{ currentApp.subtitle }}</p>
            </div>
          </div>

          <div class="flex items-center gap-1.5 shrink-0">
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-xl bg-white/6 hover:bg-white/14 text-xs text-zinc-300 hover:text-white inline-flex items-center gap-1.5 transition-colors"
              title="切换至独立全屏页面打开"
              @click="openFullscreenPage"
            >
              <ExternalLink class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">全屏页</span>
            </button>

            <button
              type="button"
              class="p-1.5 rounded-xl bg-white/6 hover:bg-white/14 text-zinc-300 hover:text-white transition-colors"
              :title="maximized ? '还原窗口尺寸' : '最大化窗口'"
              @click="maximized = !maximized"
            >
              <Minimize2 v-if="maximized" class="w-3.5 h-3.5" />
              <Maximize2 v-else class="w-3.5 h-3.5" />
            </button>

            <button
              type="button"
              class="p-1.5 rounded-xl bg-white/6 hover:bg-rose-500/25 text-zinc-300 hover:text-rose-200 transition-colors"
              title="关闭窗口"
              @click="closeWindow"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
        </header>

        <!-- 应用主体内容区 -->
        <div
          class="flex-1 min-h-0"
          :class="
            currentApp.path === '/apps/anydrop'
              ? 'overflow-hidden flex flex-col'
              : isFlexApp
                ? 'overflow-hidden p-3 sm:p-4 flex flex-col'
                : 'overflow-y-auto p-4 sm:p-5'
          "
        >
          <Suspense>
            <component :is="currentApp.component" :key="currentApp.path" />
            <template #fallback>
              <div class="flex-1 h-full flex items-center justify-center text-sm text-zinc-400 py-16">
                正在加载 {{ currentApp.title }}...
              </div>
            </template>
          </Suspense>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, ref } from 'vue'
import { ExternalLink, Maximize2, Minimize2, X } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import { usePortalStore } from '@/stores/portal'
import { getCoreApp } from '@/utils/coreApps'

provide('inAppModal', true)

const portal = usePortalStore()
const router = useRouter()
const maximized = ref(false)

const currentApp = computed(() => getCoreApp(portal.activeModalAppPath))

// Anydrop 与 Terminal 自身内部管理完整滚动区，因此在 Modal 内采用全高 flex 贴合铺满
const isFlexApp = computed(
  () => currentApp.value?.path === '/apps/anydrop' || currentApp.value?.path === '/apps/terminal',
)

function closeWindow() {
  portal.closeModalApp()
}

function openFullscreenPage() {
  const path = currentApp.value?.path
  portal.closeModalApp()
  if (path) {
    void router.push(path)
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
