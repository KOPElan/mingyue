import { defineAsyncComponent, type Component } from 'vue'

export interface CoreAppDefinition {
  path: string
  title: string
  subtitle: string
  icon: string
  accent: string
  component: Component
}

export const CORE_APPS: Record<string, CoreAppDefinition> = {
  '/apps/files': {
    path: '/apps/files',
    title: '文件管理器',
    subtitle: '流式大文件传输 · 在线预览编辑 · 内置 WebDAV',
    icon: 'folder-open',
    accent: 'amber',
    component: defineAsyncComponent(() => import('@/pages/FilesPage.vue')),
  },
  '/apps/anydrop': {
    path: '/apps/anydrop',
    title: 'Anydrop 快传',
    subtitle: '跨设备文字、链接卡片与多媒体实时流转',
    icon: 'send',
    accent: 'violet',
    component: defineAsyncComponent(() => import('@/pages/AnydropPage.vue')),
  },
  '/apps/docker': {
    path: '/apps/docker',
    title: 'Docker 容器',
    subtitle: '受控容器生命周期管理 · 日志查看 · 一键上墙',
    icon: 'box',
    accent: 'cyan',
    component: defineAsyncComponent(() => import('@/pages/DockerPage.vue')),
  },
  '/apps/disks': {
    path: '/apps/disks',
    title: '磁盘管理',
    subtitle: '物理磁盘拓扑 · 分区与网络挂载 · SMART 健康 · 电源休眠',
    icon: 'hard-drive',
    accent: 'emerald',
    component: defineAsyncComponent(() => import('@/pages/DisksPage.vue')),
  },
  '/apps/shares': {
    path: '/apps/shares',
    title: '共享管理',
    subtitle: 'Samba (SMB) 共享 · 访问账号 · NFS 高速网络导出',
    icon: 'share-2',
    accent: 'indigo',
    component: defineAsyncComponent(() => import('@/pages/SharesPage.vue')),
  },
  '/apps/terminal': {
    path: '/apps/terminal',
    title: '终端',
    subtitle: '本机仿真终端 (xterm.js) · 多标签会话 · 受控权限边界',
    icon: 'terminal',
    accent: 'obsidian',
    component: defineAsyncComponent(() => import('@/pages/TerminalPage.vue')),
  },
}

export function normalizeCoreAppPath(rawUrl: string): string | null {
  const path = rawUrl.trim()
  if (path === '/apps/storage' || path === '/workspace/storage') {
    return '/apps/disks'
  }
  if (path.startsWith('/workspace/')) {
    const mapped = '/apps/' + path.slice('/workspace/'.length)
    if (mapped in CORE_APPS) return mapped
  }
  if (path in CORE_APPS) {
    return path
  }
  return null
}

export function getCoreApp(rawUrl: string | null | undefined): CoreAppDefinition | null {
  if (!rawUrl) return null
  const normalized = normalizeCoreAppPath(rawUrl)
  if (!normalized) return null
  return CORE_APPS[normalized] ?? null
}
