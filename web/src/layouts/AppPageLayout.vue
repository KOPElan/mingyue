<template>
  <div class="app-page my-app-shell min-h-dvh my-canvas-page relative">
    <!-- 全屏页面底层毛玻璃背景（与弹窗同款，同级 sibling 避免嵌套 backdrop-filter） -->
    <div
      class="my-window-glass-bg fixed inset-0 z-0 pointer-events-none"
      aria-hidden="true"
    />

    <!-- 顶部柔和渐隐遮罩（位于固定悬浮液态玻璃胶囊下方） -->
    <div
      class="my-window-top-scrim fixed top-0 inset-x-0 h-[72px] z-20 pointer-events-none"
      aria-hidden="true"
    />

    <!-- 固定悬浮液态玻璃胶囊顶栏（内容在顶栏下方滚动穿越） -->
    <MyNavbar
      variant="split"
      wrap-center
      :center-id="centerTargetId"
      :sticky="false"
      :container="false"
      :title="t(appMeta.titleKey)"
      show-back
      :back-label="t('layout.portalHome')"
      class="fixed top-3 sm:top-4 inset-x-0 z-30 pointer-events-none select-none max-w-7xl mx-auto px-3 sm:px-6"
      @back="router.push('/')"
    >
      <template #icon>
        <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" bare />
      </template>

      <template #actions>
        <AppHeaderActions target="page" />
        <NotificationBell />
        <MyButton
          variant="ghost"
          size="icon-sm"
          :title="t('layout.systemSettings')"
          :aria-label="t('layout.systemSettings')"
          @click="router.push('/system/features')"
        >
          <Settings class="w-4 h-4" />
        </MyButton>
      </template>
    </MyNavbar>

    <!-- 独立全宽纯净实心应用内容区 -->
    <div
      class="app-page-content relative z-10 max-w-7xl mx-auto px-3 sm:px-6 pt-[76px] sm:pt-[84px]"
      :class="{
        'h-dvh overflow-hidden flex flex-col pb-10 md:pb-5': isChatApp,
        'pb-4 md:h-dvh md:overflow-hidden md:flex md:flex-col md:pb-5': isFilesApp,
        'pb-6 sm:pb-8': !isChatApp && !isFilesApp,
      }"
    >
      <main
        :class="{
          'flex-1 min-h-0 flex flex-col': isChatApp,
          'md:flex-1 md:min-h-0 md:flex md:flex-col': isFilesApp,
        }"
      >
        <RouterView />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Settings } from 'lucide-vue-next'
import { MyButton, MyNavbar } from '@mingyue-ui/vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeaderActions from '@/components/AppHeaderActions.vue'
import AppIcon from '@/components/AppIcon.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import { getAppHeaderCenterTargetId } from '@/composables/useAppHeader'
import { useI18n, type MessageKey } from '@/i18n'
import { CORE_APPS } from '@/utils/coreApps'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const centerTargetId = getAppHeaderCenterTargetId('page')

// 聊天页由容器扣除实际顶栏和移动端 Dock 的空间。文件页仅桌面端锁定视口。
const isChatApp = computed(() => route.path === '/apps/agents' || route.path === '/apps/anydrop')
const isFilesApp = computed(() => route.path === '/apps/files')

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

<style scoped>
@media (max-width: 639px) {
  .app-page-content {
    padding-top: calc(76px + var(--my-header-extra, 0px));
  }

  .my-window-top-scrim {
    height: calc(72px + var(--my-header-extra, 0px));
  }
}
</style>
