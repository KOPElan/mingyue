<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 门户视觉与问候语设置 -->
    <form class="fluent-acrylic rounded-2xl p-6 space-y-4" @submit.prevent="savePortalConfig">
      <div>
        <h2 class="text-lg font-semibold text-white">个人门户外观与时钟设置</h2>
        <p class="text-xs text-zinc-400 mt-0.5">自定义主页顶部的品牌标题、欢迎问候语与时间制式</p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">门户桌面标题</label>
          <input
            v-model="portalForm.title"
            required
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">顶部问候语</label>
          <input
            v-model="portalForm.greeting"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
      </div>

      <label class="inline-flex items-center gap-2.5 text-sm text-zinc-300 cursor-pointer pt-1">
        <input
          v-model="portalForm.clock_24h"
          type="checkbox"
          class="rounded accent-sky-400 w-4 h-4"
        />
        <span>使用 24 小时制数字时钟</span>
      </label>

      <!-- 核心应用打开方式配置 -->
      <div class="space-y-2 pt-2 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">核心应用默认打开方式</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            控制点击文件管理器、Anydrop、Docker、磁盘、共享、终端等内置应用时的呈现方式
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
          <button
            type="button"
            class="text-left rounded-xl p-3.5 border transition-all"
            :class="
              portalForm.app_launch_mode === 'modal'
                ? 'bg-sky-500/15 border-sky-400/60 ring-1 ring-sky-400/30'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
            "
            @click="portalForm.app_launch_mode = 'modal'"
          >
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">窗口模式 (Modal)</span>
              <span
                v-if="portalForm.app_launch_mode === 'modal'"
                class="text-[10px] px-2 py-0.5 rounded-full bg-sky-400/20 text-sky-300"
              >
                当前选择
              </span>
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              在当前页面上方以毛玻璃窗口弹出，随时可通过底部 Dock 切换应用或一键切全屏页。
            </p>
          </button>

          <button
            type="button"
            class="text-left rounded-xl p-3.5 border transition-all"
            :class="
              portalForm.app_launch_mode === 'fullscreen'
                ? 'bg-sky-500/15 border-sky-400/60 ring-1 ring-sky-400/30'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
            "
            @click="portalForm.app_launch_mode = 'fullscreen'"
          >
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">全屏页面模式</span>
              <span
                v-if="portalForm.app_launch_mode === 'fullscreen'"
                class="text-[10px] px-2 py-0.5 rounded-full bg-sky-400/20 text-sky-300"
              >
                当前选择
              </span>
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              点击后直接路由跳转至独立全宽页面（/apps/*），最大化内容操作视野。
            </p>
          </button>
        </div>
      </div>

      <div class="pt-2">
        <button
          type="submit"
          :disabled="savingPortal"
          class="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium text-sm transition-colors disabled:opacity-50"
        >
          {{ savingPortal ? '保存中...' : '保存门户配置' }}
        </button>
      </div>
    </form>

    <!-- 管理员密码修改 -->
    <form class="fluent-acrylic rounded-2xl p-6 space-y-4" @submit.prevent="saveNewPassword">
      <div>
        <h2 class="text-lg font-semibold text-white">修改管理员登录密码</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          当前登录账号：<code class="text-sky-300">{{ session.user?.username }}</code>
        </p>
      </div>

      <div class="space-y-3 max-w-md">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">当前密码</label>
          <input
            v-model="pwdForm.currentPassword"
            type="password"
            required
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">新密码 (至少 8 位)</label>
          <input
            v-model="pwdForm.newPassword"
            type="password"
            required
            minlength="8"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
      </div>

      <div class="pt-2">
        <button
          type="submit"
          :disabled="savingPwd"
          class="px-5 py-2 rounded-xl bg-white/10 hover:bg-white/18 text-white font-medium text-sm transition-colors disabled:opacity-50"
        >
          {{ savingPwd ? '提交中...' : '更新登录密码' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { apiClient, extractApiError } from '@/api/client'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'

const portal = usePortalStore()
const session = useSessionStore()
const toast = useToastStore()

const savingPortal = ref(false)
const savingPwd = ref(false)

const portalForm = reactive({
  title: portal.settings.title,
  greeting: portal.settings.greeting,
  clock_24h: portal.settings.clock_24h,
  app_launch_mode: portal.settings.app_launch_mode || 'modal',
})

const pwdForm = reactive({
  currentPassword: '',
  newPassword: '',
})

watch(
  () => portal.settings,
  (s) => {
    portalForm.title = s.title
    portalForm.greeting = s.greeting
    portalForm.clock_24h = s.clock_24h
    portalForm.app_launch_mode = s.app_launch_mode === 'fullscreen' ? 'fullscreen' : 'modal'
  },
  { immediate: true },
)

async function savePortalConfig() {
  savingPortal.value = true
  try {
    await portal.saveSettings({ ...portalForm })
    toast.success('门户设置已保存')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '保存失败')
  } finally {
    savingPortal.value = false
  }
}

async function saveNewPassword() {
  savingPwd.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/auth/password', {
      body: {
        current_password: pwdForm.currentPassword,
        new_password: pwdForm.newPassword,
      },
    })
    if (error) {
      throw new Error(extractApiError(error, '修改密码失败'))
    }
    pwdForm.currentPassword = ''
    pwdForm.newPassword = ''
    toast.success('管理员密码已更新')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '修改密码失败')
  } finally {
    savingPwd.value = false
  }
}
</script>
