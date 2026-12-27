<template>
  <div class="app-page min-h-screen my-canvas-page relative">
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
    <div class="fixed top-3 sm:top-4 inset-x-0 z-30 pointer-events-none select-none">
      <MyNavbar
        variant="split"
        :sticky="false"
        :container="false"
        :title="t(appMeta.titleKey)"
        show-back
        :back-label="t('layout.portalHome')"
        class="max-w-7xl mx-auto px-3 sm:px-6 pointer-events-none [&_.my-navbar-segment]:pointer-events-auto [&_.my-navbar-center>*]:pointer-events-auto"
        @back="router.push('/')"
      >
        <template #icon>
          <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" bare />
        </template>

        <template #center>
          <div
            :id="centerTargetId"
            class="app-header-center w-full flex items-center justify-center min-w-0 sm:px-1 pointer-events-none [&>*]:pointer-events-auto"
          />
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
    </div>

    <!-- 独立全宽纯净实心应用内容区 -->
    <div
      class="app-page-content relative z-10 max-w-7xl mx-auto px-3 sm:px-6 pt-[76px] sm:pt-[84px]"
      :class="
        isViewportFlexApp
          ? 'pb-4 md:h-dvh md:overflow-hidden md:flex md:flex-col md:pb-5'
          : 'pb-6 sm:pb-8'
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

<style scoped>
/* A teleported search or tab strip needs a full row on phones. */
@media (max-width: 639px) {
  .app-page :deep(.my-navbar-split) {
    flex-wrap: wrap;
    gap: 8px;
  }

  .app-page :deep(.my-navbar-segment[data-has-back]) {
    flex-shrink: 1;
  }

  .app-page :deep(.my-navbar-center) {
    order: 1;
    flex: 0 0 100%;
  }

  .app-page :deep(.my-navbar-center:not(:has(.app-header-center > *))) {
    display: none;
  }

  .app-page:has(.app-header-center > *) {
    --app-header-extra: 52px;
  }

  .app-page-content {
    padding-top: calc(76px + var(--app-header-extra, 0px));
  }

  .my-window-top-scrim {
    height: calc(72px + var(--app-header-extra, 0px));
  }
}
</style>
