<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 pt-6 pb-28 flex flex-col lg:flex-row gap-6">
    <!-- 左侧系统管理工作台导航栏（仅收敛宿主机系统管理功能） -->
    <aside class="w-full lg:w-64 shrink-0">
      <div class="fluent-acrylic rounded-2xl p-3.5 space-y-4 lg:sticky lg:top-6">
        <div class="flex items-center justify-between px-2 pt-1">
          <button
            type="button"
            class="inline-flex items-center gap-2 text-sm font-medium text-sky-300 hover:text-sky-200"
            @click="router.push('/')"
          >
            <ArrowLeft class="w-4 h-4" />
            <span>返回门户桌面</span>
          </button>
          <span class="text-[11px] px-2 py-0.5 rounded-full bg-white/8 text-zinc-400">系统</span>
        </div>

        <div class="px-2 text-[11px] font-medium uppercase tracking-wider text-zinc-500">
          系统设置
        </div>

        <nav class="space-y-1">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="flex items-center justify-between px-3 py-2.5 rounded-xl text-sm transition-colors"
            :class="
              route.path === item.to
                ? 'bg-blue-500/15 text-blue-300 ring-1 ring-blue-400/30 font-medium'
                : 'text-zinc-300 hover:bg-white/8 hover:text-white'
            "
          >
            <div class="flex items-center gap-2.5">
              <component :is="item.icon" class="w-4 h-4 shrink-0" />
              <span>{{ item.label }}</span>
            </div>
          </RouterLink>
        </nav>

        <!-- 实时服务器摘要小卡片 -->
        <div
          v-if="telemetry.snapshot"
          class="rounded-xl bg-black/30 border border-white/6 p-3 space-y-2 text-xs"
        >
          <div class="flex items-center justify-between text-zinc-400">
            <span class="truncate font-medium text-zinc-200">
              {{ telemetry.snapshot.hostname || 'Local Host' }}
            </span>
            <span class="text-emerald-400">● 在线</span>
          </div>
          <div class="flex items-center justify-between text-zinc-400">
            <span>CPU {{ telemetry.snapshot.cpu_percent.toFixed(0) }}%</span>
            <span>内存 {{ telemetry.snapshot.mem_percent.toFixed(0) }}%</span>
          </div>
        </div>
      </div>
    </aside>

    <!-- 右侧系统管理主视图 -->
    <main class="flex-1 min-w-0">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { ArrowLeft, LayoutGrid, ShieldCheck, SlidersHorizontal, UserCog } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { useTelemetryStore } from '@/stores/telemetry'

const router = useRouter()
const route = useRoute()
const telemetry = useTelemetryStore()

const navItems = [
  { to: '/system/features', label: '特权与系统中心', icon: ShieldCheck },
  { to: '/system/portal', label: '门户设置', icon: LayoutGrid },
  { to: '/system/account', label: '账户设置', icon: UserCog },
  { to: '/system/apps', label: '应用设置', icon: SlidersHorizontal },
]
</script>
