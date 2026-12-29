import { createRouter, createWebHistory } from 'vue-router'
import { useSessionStore } from '@/stores/session'
import { trackNavigation } from './navigation'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/setup',
      name: 'setup',
      component: () => import('@/pages/SetupPage.vue'),
      meta: { public: true },
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/pages/LoginPage.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      name: 'portal-home',
      component: () => import('@/pages/PortalHomePage.vue'),
    },
    // 独立应用模式（无系统管理侧边栏，最大化沉浸内容视野）
    {
      path: '/apps',
      component: () => import('@/layouts/AppPageLayout.vue'),
      redirect: '/apps/files',
      children: [
        {
          path: 'files',
          name: 'app-files',
          component: () => import('@/pages/FilesPage.vue'),
        },
        {
          path: 'anydrop',
          name: 'app-anydrop',
          component: () => import('@/pages/AnydropPage.vue'),
        },
        {
          path: 'notes',
          name: 'app-notes',
          component: () => import('@/pages/NotesPage.vue'),
        },
        {
          path: 'docker',
          name: 'app-docker',
          component: () => import('@/pages/DockerPage.vue'),
        },
        {
          path: 'disks',
          name: 'app-disks',
          component: () => import('@/pages/DisksPage.vue'),
        },
        {
          path: 'shares',
          name: 'app-shares',
          component: () => import('@/pages/SharesPage.vue'),
        },
        {
          path: 'terminal',
          name: 'app-terminal',
          component: () => import('@/pages/TerminalPage.vue'),
        },
        {
          path: 'ops',
          name: 'app-ops',
          component: () => import('@/pages/OpsPage.vue'),
        },
        {
          path: 'cron',
          name: 'app-cron',
          component: () => import('@/pages/CronPage.vue'),
        },
        {
          path: 'agents',
          name: 'app-agents',
          component: () => import('@/pages/AgentsPage.vue'),
        },
        {
          path: 'all',
          name: 'app-all',
          component: () => import('@/pages/AllAppsPage.vue'),
        },
        {
          path: 'store',
          name: 'app-store',
          component: () => import('@/pages/AppStorePage.vue'),
        },
        {
          path: 'storage',
          redirect: '/apps/disks',
        },
      ],
    },
    // 系统管理工作台（仅收敛宿主机系统与账户管理功能）
    {
      path: '/system',
      component: () => import('@/layouts/SystemLayout.vue'),
      redirect: '/system/features',
      children: [
        {
          path: 'features',
          name: 'system-features',
          component: () => import('@/pages/FeaturesCenterPage.vue'),
        },
        {
          path: 'portal',
          name: 'system-portal',
          component: () => import('@/pages/PortalSettingsPage.vue'),
        },
        {
          path: 'account',
          name: 'system-account',
          component: () => import('@/pages/AccountSettingsPage.vue'),
        },
        {
          path: 'apps',
          name: 'system-apps',
          component: () => import('@/pages/AppSettingsPage.vue'),
        },
        {
          path: 'agents',
          name: 'system-agents',
          component: () => import('@/pages/AgentSettingsPage.vue'),
        },
        {
          path: 'icons',
          name: 'system-icons',
          component: () => import('@/pages/IconSettingsPage.vue'),
        },
        {
          path: 'store',
          name: 'system-store',
          component: () => import('@/pages/StoreSettingsPage.vue'),
        },
        {
          path: 'store/:storeId',
          name: 'system-store-local',
          component: () => import('@/pages/LocalStoreManagePage.vue'),
        },
        {
          path: 'maintenance',
          name: 'system-maintenance',
          component: () => import('@/pages/SystemMaintenancePage.vue'),
        },
        {
          path: 'settings',
          redirect: '/system/portal',
        },
      ],
    },
    // 兼容旧版 /workspace/* 路由与历史数据库中的 Dock/卡片路径
    { path: '/workspace', redirect: '/system/features' },
    { path: '/workspace/features', redirect: '/system/features' },
    { path: '/workspace/settings', redirect: '/system/portal' },
    { path: '/workspace/files', redirect: '/apps/files' },
    { path: '/workspace/anydrop', redirect: '/apps/anydrop' },
    { path: '/workspace/docker', redirect: '/apps/docker' },
    { path: '/workspace/storage', redirect: '/apps/disks' },
  ],
})

export const { pending: pendingRoute, failed: failedRoute } = trackNavigation(router, async (to) => {
  const session = useSessionStore()
  if (!session.loaded) {
    await session.refreshStatus()
  }

  if (!session.initialized) {
    if (to.name !== 'setup') return { name: 'setup' }
    return true
  }

  if (to.name === 'setup') {
    return session.authenticated ? { name: 'portal-home' } : { name: 'login' }
  }

  if (!session.authenticated && !to.meta.public) {
    return { name: 'login' }
  }

  if (session.authenticated && to.name === 'login') {
    return { name: 'portal-home' }
  }

  return true
})

export default router
