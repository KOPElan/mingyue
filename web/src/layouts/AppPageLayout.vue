<template>
  <div class="min-h-screen app-canvas-page relative">
    <!-- 全屏页面底层毛玻璃背景（与弹窗同款，同级 sibling 避免嵌套 backdrop-filter） -->
    <div
      class="app-window-glass-bg fixed inset-0 z-0 pointer-events-none"
      aria-hidden="true"
    />

    <!-- 顶部柔和渐隐遮罩（位于固定悬浮液态玻璃胶囊下方） -->
    <div
      class="app-window-top-scrim fixed top-0 inset-x-0 h-[72px] z-20 pointer-events-none"
      aria-hidden="true"
    />

    <!-- 固定悬浮液态玻璃胶囊顶栏（内容在顶栏下方滚动穿越） -->
    <header class="fixed top-3 sm:top-4 inset-x-0 z-30 pointer-events-none px-3 sm:px-6 select-none">
      <div class="max-w-7xl mx-auto flex items-center justify-between gap-2.5 sm:gap-4">
        <div
          v-liquid-glass
          class="liquid-glass liquid-pill pointer-events-auto h-[44px] flex items-center gap-2 pl-1.5 pr-3.5 min-w-0 shrink-0"
        >
          <button
            type="button"
            class="btn-secondary btn-icon-sm shrink-0"
            :title="t('layout.portalHome')"
            :aria-label="t('layout.portalHome')"
            @click="router.push('/')"
          >
            <ArrowLeft class="w-4 h-4" />
          </button>

          <div class="h-4 w-px bg-white/12 shrink-0" />

          <div class="flex items-center gap-2 min-w-0">
            <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" bare />
            <div class="min-w-0">
              <h1 class="text-sm font-semibold text-white truncate">{{ t(appMeta.titleKey) }}</h1>
            </div>
          </div>
        </div>

        <div
          id="app-header-center-page"
          class="flex-1 flex items-center justify-center min-w-0 px-1 pointer-events-none [&>*]:pointer-events-auto"
        />

        <div
          v-liquid-glass
          class="liquid-glass liquid-pill pointer-events-auto h-[44px] flex items-center gap-1 px-1.5 shrink-0"
        >
          <AppHeaderActions target="page" />
          <NotificationBell />
          <button
            type="button"
            :title="t('layout.systemSettings')"
            :aria-label="t('layout.systemSettings')"
            class="btn-secondary btn-icon-sm"
            @click="router.push('/system/features')"
          >
            <Settings class="w-4 h-4" />
          </button>
        </div>
      </div>
    </header>

    <!-- 独立全宽纯净实心应用内容区 -->
    <div
      class="relative z-10 max-w-7xl mx-auto px-3 sm:px-6 pt-[76px] sm:pt-[84px]"
      :class="
        isViewportFlexApp
          ? 'pb-14 md:h-dvh md:overflow-hidden md:flex md:flex-col md:pb-24'
          : 'pb-20 sm:pb-28'
      "
    >
      <main :class="isViewportFlexApp ? 'md:flex-1 md:min-h-0 md:flex md:flex-col' : ''">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, Settings } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import AppHeaderActions from '@/components/AppHeaderActions.vue'
import AppIcon from '@/components/AppIcon.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import { useI18n, type MessageKey } from '@/i18n'
import { CORE_APPS } from '@/utils/coreApps'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// 内部自行管理独立分栏滚动区的应用，在桌面端锁定视口高度避免出现整页双滚动条
const isViewportFlexApp = computed(
  () =>
    route.path === '/apps/agents' ||
    route.path === '/apps/anydrop' ||
    route.path === '/apps/files',
)

const appMeta = computed<{ titleKey: MessageKey; subtitleKey: MessageKey; icon: string; accent: string }>(() => {
  const found = CORE_APPS[route.path]
  if (found) {
    return {
      titleKey: found.titleKey,
      subtitleKey: found.subtitleKey,
      icon: found.icon,
      accent: found.accent,
    }
  }
  return {
    titleKey: 'app.fallback.title',
    subtitleKey: 'app.fallback.subtitle',
    icon: 'globe',
    accent: 'sky',
  }
})
</script>
