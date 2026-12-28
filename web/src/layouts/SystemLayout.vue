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
        <MyPanel as="aside" class="w-full lg:w-64 lg:self-start shrink-0 rounded-2xl p-2.5 sm:p-3.5 space-y-2.5 lg:space-y-4 lg:sticky lg:top-6">
          <div class="flex items-center justify-between px-1.5 sm:px-2 pt-0.5">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 sm:gap-2 text-xs sm:text-sm font-medium my-accent-text hover:opacity-85 transition-opacity cursor-pointer"
              @click="router.push('/')"
            >
              <ArrowLeft class="w-4 h-4" />
              <span>{{ t('layout.backHome') }}</span>
            </button>
            <MyBadge>{{ t('common.system') }}</MyBadge>
          </div>

          <!-- 移动端横向滚动导航 -->
          <nav class="flex lg:hidden gap-1 overflow-x-auto no-scrollbar p-[3px] -m-[3px]">
            <RouterLink
              v-for="item in navItems"
              :key="item.to"
              :to="item.to"
              class="flex items-center justify-between px-3 py-2 rounded-xl text-xs whitespace-nowrap shrink-0 transition-colors"
              :class="
                route.path === item.to
                  ? 'my-accent-active font-medium'
                  : 'my-nav-item w-auto'
              "
            >
              <div class="flex items-center gap-2">
                <component :is="item.icon" class="w-4 h-4 shrink-0" />
                <span>{{ t(item.labelKey) }}</span>
              </div>
            </RouterLink>
          </nav>

          <!-- 桌面端垂直分组导航（复用 @mingyue-ui/vue MyNavList） -->
          <MyNavList
            class="hidden lg:flex"
            :model-value="route.path"
            :groups="navGroups"
            :aria-label="t('layout.systemSettings')"
            @select="(item) => router.push(item.id)"
          >
            <template #item-icon="{ item }">
              <component :is="navIconMap[item.id]" class="w-4 h-4 shrink-0" />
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
        </MyPanel>
      </template>

      <!-- 右侧系统管理主视图 -->
      <main class="flex-1 min-w-0">
        <RouterView />
      </main>
    </MySplitLayout>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowLeft, Bot, DatabaseBackup, Image, LayoutGrid, ShieldCheck, ShoppingBag, SlidersHorizontal, UserCog } from 'lucide-vue-next'
import { MyBadge, MyNavList, MyPanel, MySplitLayout, type MyNavListGroup } from '@mingyue-ui/vue'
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

const navIconMap: Record<string, typeof ShieldCheck> = Object.fromEntries(
  navItems.map((item) => [item.to, item.icon]),
)

const navGroups = computed<MyNavListGroup[]>(() => [
  {
    id: 'system',
    label: t('layout.systemSettings'),
    items: navItems.map((item) => ({
      id: item.to,
      label: t(item.labelKey),
    })),
  },
])
</script>
