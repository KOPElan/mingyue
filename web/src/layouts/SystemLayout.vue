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
        <MyPanel
          v-if="narrow"
          class="system-toolbar sticky top-2 z-20 flex items-center justify-between gap-2 rounded-2xl p-2"
        >
          <MyButton
            variant="soft" size="sm" class="min-w-0"
            aria-controls="system-navigation"
            aria-haspopup="dialog"
            :aria-expanded="drawerOpen"
            :aria-label="t('layout.systemSettings') + ' · ' + t(currentItem.labelKey)"
            @click="drawerOpen = true"
          >
            <Menu class="size-4 shrink-0" />
            <span class="truncate">{{ t(currentItem.labelKey) }}</span>
          </MyButton>
          <RouterLink to="/" class="my-btn shrink-0" data-variant="ghost" data-size="sm" :aria-label="t('layout.backHome')">
            <ArrowLeft class="hidden size-4 sm:block" />
            <span class="hidden sm:inline">{{ t('layout.backHome') }}</span>
            <House class="size-4 sm:hidden" />
          </RouterLink>
        </MyPanel>

        <!-- 抽屉挂到 body，覆盖整个视口与 Dock，不随设置页的滚动高度拉伸。 -->
        <Teleport to="body" :disabled="!narrow">
          <div :class="narrow ? ['fixed inset-0 z-[100]', { 'pointer-events-none': !drawerOpen }] : 'contents'">
            <MySidebar
              id="system-navigation"
              v-model:mobile-open="drawerOpen"
              :drawer="narrow"
              :role="narrow ? 'dialog' : undefined"
              :aria-modal="narrow || undefined"
              :aria-label="t('layout.systemSettings')"
              :width="narrow ? '19rem' : '16rem'"
              :class="narrow ? 'system-drawer rounded-r-2xl' : 'my-panel sticky top-6 self-start rounded-2xl'"
              class="p-3.5 gap-4"
            >
              <div class="flex items-center justify-between px-2 pt-0.5">
                <template v-if="narrow">
                  <h2 class="text-sm font-semibold">{{ t('layout.systemSettings') }}</h2>
                  <MyButton variant="ghost" size="icon-sm" :aria-label="t('common.close')" @click="drawerOpen = false">
                    <X class="size-4" />
                  </MyButton>
                </template>
                <template v-else>
                  <RouterLink to="/" class="inline-flex items-center gap-2 text-sm font-medium my-accent-text hover:opacity-85">
                    <ArrowLeft class="size-4" />
                    <span>{{ t('layout.backHome') }}</span>
                  </RouterLink>
                  <MyBadge>{{ t('common.system') }}</MyBadge>
                </template>
              </div>
              <MyNavList
                class="min-h-0 overflow-y-auto overscroll-contain"
                :model-value="currentItem.to"
                :groups="navGroups"
                :aria-label="t('layout.systemSettings')"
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
              </MyNavList>
            </MySidebar>
          </div>
        </Teleport>
      </template>

      <!-- 右侧系统管理主视图 -->
      <main class="flex-1 min-w-0">
        <RouterView />
      </main>
    </MySplitLayout>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { ArrowLeft, Bot, DatabaseBackup, House, Image, LayoutGrid, Menu, ShieldCheck, ShoppingBag, SlidersHorizontal, UserCog, X } from 'lucide-vue-next'
import { MyBadge, MyButton, MyNavList, MyPanel, MySidebar, MySplitLayout, type MyNavListGroup } from '@mingyue-ui/vue'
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

const breakpoint = window.matchMedia?.('(width < 64rem)')
const narrow = ref(breakpoint?.matches ?? false)
const drawerOpen = ref(false)

function onBreakpoint(event: MediaQueryListEvent) {
  drawerOpen.value = false
  narrow.value = event.matches
}
breakpoint?.addEventListener('change', onBreakpoint)
onUnmounted(() => breakpoint?.removeEventListener('change', onBreakpoint))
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
.system-toolbar {
  background: var(--my-canvas-bg);
}
:global(.system-drawer .my-nav-item) {
  min-height: 2.75rem;
}
:global(html:has(.system-drawer[data-open="true"])) {
  overflow: hidden;
}
</style>
