<template>
  <div class="min-h-screen my-canvas-page system-mica-page relative">
    <!-- 全屏底层 Mica 风格毛玻璃背景（与 App 全屏页/窗口同款，同级 sibling 避免嵌套 backdrop-filter） -->
    <div
      class="system-mica-bg fixed inset-0 z-0 pointer-events-none"
      aria-hidden="true"
    />

    <MySplitLayout
      overflow="visible"
      main-overflow="visible"
      class="relative z-10 max-w-7xl mx-auto px-3 sm:px-6 pt-3.5 sm:pt-6 pb-16 sm:pb-28 flex-col lg:flex-row gap-4 sm:gap-6"
    >
      <template #left>
        <div
          v-if="narrow"
          class="system-toolbar sticky top-[calc(0.5rem+var(--my-safe-top))] z-20 flex items-center justify-between gap-2 pointer-events-none"
        >
          <MyCapsule as="button" type="button" glass hover
            class="my-glass-popover pointer-events-auto h-11 min-w-0 px-4 inline-flex items-center gap-2 text-sm font-medium cursor-pointer"
            :aria-controls="drawerOpen ? 'system-navigation' : undefined"
            aria-haspopup="dialog"
            :aria-expanded="drawerOpen"
            :aria-label="t('layout.systemSettings') + ' · ' + t(currentItem.labelKey)"
            @click="drawerOpen = true"
          >
            <Menu class="size-4 shrink-0" />
            <span class="truncate">{{ t(currentItem.labelKey) }}</span>
          </MyCapsule>
          <RouterLink to="/" :aria-label="t('layout.backHome')" class="pointer-events-auto shrink-0 rounded-full">
            <MyCapsule as="span" glass hover class="my-glass-popover h-11 min-w-11 px-3.5 inline-flex items-center justify-center gap-2 text-sm">
              <ArrowLeft class="hidden size-4 sm:block" />
              <span class="hidden sm:inline">{{ t('layout.backHome') }}</span>
              <House class="size-4 sm:hidden" />
            </MyCapsule>
          </RouterLink>
        </div>

        <aside :class="narrow ? 'contents' : 'my-panel sticky top-6 self-start w-64 shrink-0 rounded-2xl p-3.5 space-y-4'">
          <div v-if="!narrow" class="flex items-center justify-between px-2 pt-0.5">
            <RouterLink to="/" class="inline-flex items-center gap-2 text-sm font-medium my-accent-text hover:opacity-85">
              <ArrowLeft class="size-4" />
              <span>{{ t('layout.backHome') }}</span>
            </RouterLink>
            <MyBadge>{{ t('common.system') }}</MyBadge>
          </div>
          <MyResponsiveNav
            id="system-navigation"
            v-model:open="drawerOpen"
            external-trigger
            :mode="narrow ? 'drawer' : 'inline'"
            :model-value="currentItem.to"
            :groups="navGroups"
            :title="t('layout.systemSettings')"
            :close-label="t('common.close')"
            :class="narrow ? 'system-nav-mobile' : 'max-h-[calc(100dvh-12rem)] overflow-y-auto overscroll-contain'"
            @update:model-value="navigate"
          >
            <template #item-icon="{ item }">
              <component :is="navIconMap[item.id]" class="size-4 shrink-0" />
            </template>
            <template #footer>
              <div class="space-y-3 pt-2">
                <!-- 实时服务器摘要小卡片 -->
                <MyPanel sub
                  v-if="telemetry.snapshot"
                  class="rounded-xl p-3 space-y-2 text-xs"
                >
                  <div class="flex items-center justify-between text-zinc-400">
                    <span class="truncate font-medium text-zinc-200">
                      {{ telemetry.snapshot.hostname || 'Local Host' }}
                    </span>
                    <span class="text-emerald-400">● {{ t('common.online') }}</span>
                  </div>
                  <div class="flex items-center justify-between text-zinc-400">
                    <span>CPU {{ telemetry.snapshot.cpu_percent.toFixed(0) }}%</span>
                    <span>{{ t('home.memory', { percent: telemetry.snapshot.mem_percent.toFixed(0) }) }}</span>
                  </div>
                </MyPanel>

                <!-- 版本号标识 -->
                <div class="flex items-center justify-between px-2 text-[11px] text-zinc-500">
                  <span>MingYue</span>
                  <span v-if="appVersion" class="font-mono">v{{ appVersion.replace(/^v/i, '') }}</span>
                </div>
              </div>
            </template>
          </MyResponsiveNav>
        </aside>
      </template>

      <!-- 右侧系统管理主视图 -->
      <main class="flex-1 min-w-0" :inert="drawerOpen || undefined">
        <RouterView />
      </main>
    </MySplitLayout>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Bot, DatabaseBackup, House, Image, LayoutGrid, Menu, ShieldCheck, ShoppingBag, SlidersHorizontal, UserCog } from 'lucide-vue-next'
import { MyBadge, MyCapsule, MyPanel, MyResponsiveNav, MySplitLayout, useBreakpoint, type MyNavListGroup } from '@mingyue-ui/vue'
import { useRoute, useRouter } from 'vue-router'
import { apiClient } from '@/api/client'
import { useI18n, type MessageKey } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const telemetry = useTelemetryStore()
const appVersion = ref('')

onMounted(async () => {
  const { data } = await apiClient.GET('/api/v1/system/version')
  if (data?.current_version) {
    appVersion.value = data.current_version
  }
})

const navItems: { to: string; labelKey: MessageKey; icon: typeof ShieldCheck }[] = [
  { to: '/system/features', labelKey: 'layout.navFeatures', icon: ShieldCheck },
  { to: '/system/portal', labelKey: 'layout.navPortal', icon: LayoutGrid },
  { to: '/system/account', labelKey: 'layout.navAccount', icon: UserCog },
  { to: '/system/apps', labelKey: 'layout.navApps', icon: SlidersHorizontal },
  { to: '/system/agents', labelKey: 'layout.navAgents', icon: Bot },
  { to: '/system/icons', labelKey: 'layout.navIcons', icon: Image },
  { to: '/system/store', labelKey: 'layout.navStore', icon: ShoppingBag },
  { to: '/system/maintenance', labelKey: 'layout.navMaintenance', icon: DatabaseBackup },
]

const currentItem = computed(() => navItems.find(item =>
  route.path === item.to || route.path.startsWith(item.to + '/'),
) ?? navItems[0]!)

const narrow = useBreakpoint('lg')
const drawerOpen = ref(false)
watch(() => route.fullPath, () => { drawerOpen.value = false })

function navigate(path: string) {
  drawerOpen.value = false
  if (path !== route.path) void router.push(path)
}

const navIconMap: Record<string, typeof ShieldCheck> = Object.fromEntries(
  navItems.map((item) => [item.to, item.icon]),
)

const navGroups = computed<MyNavListGroup[]>(() => [
  {
    id: 'system',
    label: narrow.value ? undefined : t('layout.systemSettings'),
    items: navItems.map((item) => ({
      id: item.to,
      label: t(item.labelKey),
    })),
  },
])
</script>

<style scoped>
:global(.system-nav-mobile .my-nav-item) {
  min-height: var(--my-touch-size);
}
</style>
