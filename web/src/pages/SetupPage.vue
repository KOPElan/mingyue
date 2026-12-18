<template>
  <div class="min-h-screen flex items-center justify-center px-4 py-12">
    <div class="fluent-acrylic w-full max-w-md rounded-3xl p-8 border border-white/15 space-y-6">
      <div class="text-center space-y-2">
        <div
          class="mx-auto w-14 h-14 rounded-2xl bg-gradient-to-br from-sky-400 to-indigo-600 flex items-center justify-center shadow-lg shadow-sky-500/25"
        >
          <Sparkles class="w-7 h-7 text-white" />
        </div>
        <h1 class="text-2xl font-semibold text-white tracking-tight">欢迎使用明月 MingYue</h1>
        <p class="text-xs text-zinc-400 leading-relaxed">
          单二进制私人 Linux 服务器管家与个人云门户 · 30 秒完成首次初始化，告别手抄长密钥
        </p>
      </div>

      <form class="space-y-4" @submit.prevent="submitSetup">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">门户桌面名称</label>
          <input
            v-model="form.portalTitle"
            placeholder="明月私人云门户"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">管理员账号 *</label>
            <input
              v-model="form.username"
              required
              minlength="2"
              placeholder="elan"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">显示称呼</label>
            <input
              v-model="form.displayName"
              placeholder="Elan"
              class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">管理员密码 (至少 8 位) *</label>
          <input
            v-model="form.password"
            type="password"
            required
            minlength="8"
            placeholder="••••••••"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">确认密码 *</label>
          <input
            v-model="form.confirmPassword"
            type="password"
            required
            minlength="8"
            placeholder="••••••••"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2.5 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="w-full py-2.5 rounded-xl bg-gradient-to-r from-sky-400 to-blue-500 hover:from-sky-300 hover:to-blue-400 text-slate-950 font-semibold text-sm shadow-lg shadow-sky-500/20 transition-all disabled:opacity-50"
        >
          {{ loading ? '正在初始化...' : '完成初始化并进入门户' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { Sparkles } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'

const router = useRouter()
const session = useSessionStore()
const toast = useToastStore()
const loading = ref(false)

const form = reactive({
  portalTitle: '明月私人云门户',
  username: 'admin',
  displayName: '',
  password: '',
  confirmPassword: '',
})

async function submitSetup() {
  if (form.password !== form.confirmPassword) {
    toast.error('两次输入的密码不一致')
    return
  }
  loading.value = true
  try {
    await session.setupOwner({
      username: form.username,
      display_name: form.displayName || form.username,
      password: form.password,
      portal_title: form.portalTitle,
    })
    toast.success('明月门户初始化成功！')
    router.replace('/')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '初始化失败')
  } finally {
    loading.value = false
  }
}
</script>
