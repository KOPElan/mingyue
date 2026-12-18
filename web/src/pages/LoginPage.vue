<template>
  <div class="min-h-screen flex items-center justify-center px-4 py-12">
    <div class="fluent-acrylic w-full max-w-sm rounded-3xl p-8 border border-white/15 space-y-6">
      <div class="text-center space-y-2">
        <div
          class="mx-auto w-14 h-14 rounded-2xl bg-gradient-to-br from-sky-400 to-indigo-600 flex items-center justify-center shadow-lg shadow-sky-500/25"
        >
          <Moon class="w-7 h-7 text-white" />
        </div>
        <h1 class="text-2xl font-semibold text-white tracking-tight">登录明月门户</h1>
        <p class="text-xs text-zinc-400">输入管理员账号与密码进入私人服务器工作台</p>
      </div>

      <form class="space-y-4" @submit.prevent="submitLogin">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">用户名</label>
          <input
            v-model="username"
            required
            autocomplete="username"
            placeholder="输入管理员用户名"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">密码</label>
          <input
            v-model="password"
            type="password"
            required
            autocomplete="current-password"
            placeholder="••••••••"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-2.5 rounded-xl bg-gradient-to-r from-sky-400 to-blue-500 hover:from-sky-300 hover:to-blue-400 text-slate-950 font-semibold text-sm shadow-lg shadow-sky-500/20 transition-all disabled:opacity-50"
        >
          {{ loading ? '验证中...' : '登 录' }}
        </button>
      </form>

      <div class="pt-2 border-t border-white/8 text-center">
        <p class="text-[11px] text-zinc-500">
          忘记密码？可在宿主机终端执行
          <code class="text-zinc-300">mingyue user reset-password</code>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Moon } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'

const router = useRouter()
const session = useSessionStore()
const toast = useToastStore()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function submitLogin() {
  loading.value = true
  try {
    await session.login(username.value, password.value)
    router.replace('/')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '登录失败')
  } finally {
    loading.value = false
  }
}
</script>
