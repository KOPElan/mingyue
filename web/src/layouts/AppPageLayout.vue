<template>
  <div class="max-w-7xl mx-auto px-3 sm:px-6 pt-3 sm:pt-5 pb-14 sm:pb-28 space-y-3 sm:space-y-5">
    <!-- 独立应用极简顶栏（无系统侧边栏，最大化内容视野） -->
    <header class="relative z-30 flex items-center justify-between gap-2.5 sm:gap-4">
      <div class="flex items-center gap-2 sm:gap-3 min-w-0">
        <button
          type="button"
          class="btn-secondary btn-sm sm:!px-3.5 sm:!py-2 shrink-0"
          @click="router.push('/')"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          <span class="sm:hidden">{{ t('common.back') }}</span>
          <span class="hidden sm:inline">{{ t('layout.portalHome') }}</span>
        </button>

        <div class="h-4 w-px bg-white/12 shrink-0" />

        <div class="flex items-center gap-2 sm:gap-2.5 min-w-0">
          <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" size="sm" />
          <div class="min-w-0">
            <h1 class="text-sm font-semibold text-white truncate">{{ t(appMeta.titleKey) }}</h1>
            <p class="text-[11px] text-zinc-400 truncate hidden sm:block">{{ t(appMeta.subtitleKey) }}</p>
          </div>
        </div>
      </div>

      <div
        id="app-header-center-page"
        class="flex-1 flex items-center justify-center min-w-0 px-2"
      />

      <div class="flex items-center gap-2 shrink-0">
        <AppHeaderActions target="page" />
        <NotificationBell />
        <button
          type="button"
          :aria-label="t('layout.systemSettings')"
          class="btn-secondary btn-icon-sm sm:!px-3.5 sm:!py-2"
          @click="router.push('/system/features')"
        >
          <ShieldCheck class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">{{ t('layout.systemSettings') }}</span>
        </button>
      </div>
    </header>

    <!-- 独立全宽应用内容区 -->
    <main>
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, ShieldCheck } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import AppHeaderActions from '@/components/AppHeaderActions.vue'
import AppIcon from '@/components/AppIcon.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import { useI18n, type MessageKey } from '@/i18n'
import { CORE_APPS } from '@/utils/coreApps'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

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
