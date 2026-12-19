<template>
  <div class="max-w-7xl mx-auto px-3 sm:px-6 pt-3 sm:pt-5 pb-14 sm:pb-28 space-y-3 sm:space-y-5">
    <!-- 独立应用极简顶栏（无系统侧边栏，最大化内容视野） -->
    <header class="flex items-center justify-between gap-2.5 sm:gap-4">
      <div class="flex items-center gap-2 sm:gap-3 min-w-0">
        <button
          type="button"
          class="btn-secondary btn-sm sm:!px-3.5 sm:!py-2 shrink-0"
          @click="router.push('/')"
        >
          <ArrowLeft class="w-3.5 h-3.5" />
          <span class="sm:hidden">返回</span>
          <span class="hidden sm:inline">门户桌面</span>
        </button>

        <div class="h-4 w-px bg-white/12 shrink-0" />

        <div class="flex items-center gap-2 sm:gap-2.5 min-w-0">
          <AppIcon :icon="appMeta.icon" :accent="appMeta.accent" size="sm" />
          <div class="min-w-0">
            <h1 class="text-sm font-semibold text-white truncate">{{ appMeta.title }}</h1>
            <p class="text-[11px] text-zinc-400 truncate hidden sm:block">{{ appMeta.subtitle }}</p>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          aria-label="系统设置"
          class="btn-secondary btn-icon-sm sm:!px-3.5 sm:!py-2"
          @click="router.push('/system/features')"
        >
          <ShieldCheck class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">系统设置</span>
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
import AppIcon from '@/components/AppIcon.vue'

const route = useRoute()
const router = useRouter()

const metaByPath: Record<string, { title: string; subtitle: string; icon: string; accent: string }> = {
  '/apps/files': {
    title: '文件管理器',
    subtitle: '流式大文件传输 · 在线预览编辑 · 内置 WebDAV',
    icon: 'folder-open',
    accent: 'amber',
  },
  '/apps/anydrop': {
    title: 'Anydrop 快传',
    subtitle: '跨设备文字、链接卡片与多媒体实时流转',
    icon: 'send',
    accent: 'violet',
  },
  '/apps/docker': {
    title: 'Docker 容器',
    subtitle: '受控容器生命周期管理 · 日志查看 · 一键上墙',
    icon: 'box',
    accent: 'cyan',
  },
  '/apps/disks': {
    title: '磁盘管理',
    subtitle: '物理磁盘拓扑 · 分区与网络挂载 · SMART 健康 · 电源休眠',
    icon: 'hard-drive',
    accent: 'emerald',
  },
  '/apps/shares': {
    title: '共享管理',
    subtitle: 'Samba (SMB) 共享 · 访问账号 · NFS 高速网络导出',
    icon: 'share-2',
    accent: 'indigo',
  },
  '/apps/terminal': {
    title: '终端',
    subtitle: '本机仿真终端 (xterm.js) · 多标签会话 · 受控权限边界',
    icon: 'terminal',
    accent: 'obsidian',
  },
}

const appMeta = computed(() => {
  return (
    metaByPath[route.path] ?? {
      title: '明月应用',
      subtitle: '独立全屏应用模式',
      icon: 'globe',
      accent: 'sky',
    }
  )
})
</script>
