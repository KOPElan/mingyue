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
