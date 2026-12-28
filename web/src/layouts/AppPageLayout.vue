<template>
  <MyAppShell
    class="app-page"
    :class="{ 'app-page-chat': isChatApp }"
    :title="t(appMeta.titleKey)"
    :back-label="t('layout.portalHome')"
    :flex-content="isChatApp || isFilesApp"
    wrap-center
    @back="router.push('/')"
  >
    <template #icon>
      <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" bare />
    </template>

    <template #actions>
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

    <RouterView />
  </MyAppShell>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Settings } from 'lucide-vue-next'
import { MyAppShell, MyButton } from '@mingyue-ui/vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '@/components/AppIcon.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import { useI18n, type MessageKey } from '@/i18n'
import { CORE_APPS } from '@/utils/coreApps'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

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
/* 覆盖 0.2.2 行内的 100vh，避免手机地址栏展开时出现外层滚动。 */
.app-page {
  min-height: 100dvh !important;
}

/* MyAppShell 的 flexContent 在平板及以上锁定视口，聊天页在手机上也需要独立滚动。 */
@media (width < 48rem) {
  .app-page-chat :deep(.my-app-shell-main) {
    height: 100dvh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    padding-bottom: 2.5rem;
  }
}

@media (width < 40rem) {
  .app-page :deep(.my-app-shell-main) {
    padding-inline: 0.75rem;
    padding-top: calc(76px + var(--my-header-extra, 0px));
  }
}
</style>
