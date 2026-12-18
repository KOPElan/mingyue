<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 当前管理员账户概览 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-3">
      <div>
        <h2 class="text-lg font-semibold text-white">账户设置</h2>
        <p class="text-xs text-zinc-400 mt-0.5">管理单机所有者管理员登录凭据与会话安全</p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs pt-1">
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <div class="text-zinc-400">当前登录账号</div>
          <div class="text-sm font-semibold text-sky-300 font-mono">
            {{ session.user?.username || '-' }}
          </div>
        </div>
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <div class="text-zinc-400">显示昵称</div>
          <div class="text-sm font-semibold text-white">
            {{ session.user?.display_name || session.user?.username || '-' }}
          </div>
        </div>
      </div>
    </section>

    <!-- 修改管理员登录密码 -->
    <form class="fluent-acrylic rounded-2xl p-6 space-y-4" @submit.prevent="saveNewPassword">
      <div>
        <h3 class="text-base font-semibold text-white">修改管理员登录密码</h3>
        <p class="text-xs text-zinc-400 mt-0.5">建议使用 8 位以上的强密码保护私人云门户</p>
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
          class="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium text-sm transition-colors disabled:opacity-50"
        >
          {{ savingPwd ? '提交中...' : '更新登录密码' }}
        </button>
      </div>
    </form>

    <!-- CLI 应急重置提示 -->
    <section class="fluent-acrylic rounded-2xl p-5 space-y-2.5 border border-white/8">
      <div class="text-sm font-medium text-white">忘记密码应急重置</div>
      <p class="text-xs text-zinc-400 leading-relaxed">
        如果未来忘记管理员密码，可在宿主机 SSH 终端使用内置 CLI 强制重置密码并自动吊销所有旧会话：
      </p>
      <div class="flex items-center justify-between gap-2 rounded-xl bg-[#090c14] border border-white/10 px-3.5 py-2.5">
        <code class="text-xs font-mono text-sky-300 truncate">{{ resetCmd }}</code>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-xs text-zinc-200 inline-flex items-center gap-1 shrink-0"
          @click="copyResetCmd"
        >
          <Copy class="w-3.5 h-3.5" />
          <span>复制</span>
        </button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { Copy } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const session = useSessionStore()
const toast = useToastStore()

const savingPwd = ref(false)
const pwdForm = reactive({
  currentPassword: '',
  newPassword: '',
})

const resetCmd = computed(
  () => `sudo mingyue user reset-password ${session.user?.username || 'admin'} '<新密码>'`,
)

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

async function copyResetCmd() {
  const ok = await copyToClipboard(resetCmd.value)
  if (ok) {
    toast.success('已复制应急重置命令')
  } else {
    toast.info(resetCmd.value)
  }
}
</script>
