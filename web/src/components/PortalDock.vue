<template>
  <div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-40 px-3">
    <nav
      aria-label="明月快捷 Dock"
      class="fluent-dock rounded-2xl px-3 py-2 flex items-center gap-2 max-w-[92vw] overflow-x-auto"
    >
      <!-- 门户桌面主页按钮 -->
      <button
        type="button"
        title="个人门户桌面"
        class="group relative flex items-center justify-center w-11 h-11 rounded-xl transition-all duration-200 hover:-translate-y-1"
        :class="route.path === '/' ? 'bg-white/15 ring-1 ring-sky-400/50' : 'hover:bg-white/10'"
        @click="router.push('/')"
      >
        <Home class="w-5 h-5 text-sky-300" />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 固定的 Dock 应用项 -->
      <button
        v-for="item in portal.dockApps"
        :key="item.id"
        type="button"
        :title="item.title"
        class="group relative flex items-center justify-center p-1 rounded-xl transition-all duration-200 hover:-translate-y-1"
        :class="isItemActive(item) ? 'ring-1 ring-sky-400/50 bg-white/10' : 'hover:bg-white/8'"
        @click="openApp(item)"
      >
        <AppIcon :icon="item.icon" :accent="item.accent" size="sm" />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 全局搜索唤醒 (Ctrl+K) -->
      <button
        type="button"
        title="全局快速跳转 (Ctrl + K)"
        class="flex items-center justify-center w-11 h-11 rounded-xl hover:bg-white/10 transition-all duration-200 hover:-translate-y-1 text-zinc-300 hover:text-white"
        @click="portal.paletteOpen = true"
      >
        <Search class="w-5 h-5" />
      </button>

      <!-- 实时连接指示灯 -->
      <div
        class="flex items-center gap-1.5 pl-2 pr-1 text-[11px] text-zinc-400 select-none shrink-0"
        :title="telemetry.sseConnected ? 'SSE 实时事件总线已连接' : '实时事件流重连中'"
      >
        <span
          class="w-2 h-2 rounded-full"
          :class="telemetry.sseConnected ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-amber-400'"
        />
        <span class="hidden sm:inline">{{ telemetry.sseConnected ? '实时' : '同步中' }}</span>
      </div>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { Home, Search } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import type { PortalApp } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'

const router = useRouter()
const route = useRoute()
const portal = usePortalStore()
const telemetry = useTelemetryStore()

function isItemActive(item: PortalApp): boolean {
  return item.url.startsWith('/') && route.path === item.url
}

function openApp(item: PortalApp) {
  if (item.open_mode === 'workspace' || item.url.startsWith('/')) {
    router.push(item.url)
    return
  }
  if (item.open_mode === 'same_tab') {
    window.location.href = item.url
    return
  }
  window.open(item.url, '_blank', 'noopener,noreferrer')
}
</script>
