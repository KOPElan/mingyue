<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 当前管理员账户概览 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-3">
      <div>
        <h2 class="text-lg font-semibold text-white">{{ t('account.title') }}</h2>
        <p class="text-xs text-zinc-400 mt-0.5">{{ t('account.subtitle') }}</p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs pt-1">
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <div class="text-zinc-400">{{ t('account.currentUser') }}</div>
          <div class="text-sm font-semibold text-sky-300 font-mono">
            {{ session.user?.username || '-' }}
          </div>
        </div>
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <div class="text-zinc-400">{{ t('account.displayName') }}</div>
          <div class="text-sm font-semibold text-white">
            {{ session.user?.display_name || session.user?.username || '-' }}
          </div>
        </div>
      </div>
    </section>

    <!-- 修改管理员登录密码 -->
    <form class="fluent-acrylic rounded-2xl p-6 space-y-4" @submit.prevent="saveNewPassword">
      <div>
        <h3 class="text-base font-semibold text-white">{{ t('account.changePwdTitle') }}</h3>
        <p class="text-xs text-zinc-400 mt-0.5">{{ t('account.changePwdDesc') }}</p>
      </div>

      <div class="space-y-3 max-w-md">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('account.currentPwd') }}</label>
          <input
            v-model="pwdForm.currentPassword"
            type="password"
            required
            class="ui-input ui-input-md"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('account.newPwd') }}</label>
          <input
            v-model="pwdForm.newPassword"
            type="password"
            required
            minlength="8"
            class="ui-input ui-input-md"
          />
        </div>
      </div>

      <div class="pt-2">
        <button
          type="submit"
          :disabled="savingPwd"
          class="btn-primary btn-lg"
        >
          {{ savingPwd ? t('common.submitting') : t('account.updatePwdBtn') }}
        </button>
      </div>
    </form>

    <!-- CLI 应急重置提示 -->
    <section class="fluent-acrylic rounded-2xl p-5 space-y-2.5 border border-white/8">
      <div class="text-sm font-medium text-white">{{ t('account.resetTitle') }}</div>
      <p class="text-xs text-zinc-400 leading-relaxed">
        {{ t('account.resetDesc') }}
      </p>
      <div class="flex items-center justify-between gap-2 rounded-xl bg-[#090c14] border border-white/10 px-3.5 py-2.5">
        <code class="text-xs font-mono text-sky-300 truncate">{{ resetCmd }}</code>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-xs text-zinc-200 inline-flex items-center gap-1 shrink-0"
          @click="copyResetCmd"
        >
          <Copy class="w-3.5 h-3.5" />
          <span>{{ t('common.copy') }}</span>
        </button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { Copy } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()
const session = useSessionStore()
const toast = useToastStore()

const savingPwd = ref(false)
const pwdForm = reactive({
  currentPassword: '',
  newPassword: '',
})

const resetCmd = computed(
  () => `sudo mingyue user reset-password ${session.user?.username || 'admin'} '<new-password>'`,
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
      throw new Error(extractApiError(error, t('account.pwdFailed')))
    }
    pwdForm.currentPassword = ''
    pwdForm.newPassword = ''
    toast.success(t('account.pwdUpdated'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('account.pwdFailed'))
  } finally {
    savingPwd.value = false
  }
}

async function copyResetCmd() {
  const ok = await copyToClipboard(resetCmd.value)
  if (ok) {
    toast.success(t('account.resetCopied'))
  } else {
    toast.info(resetCmd.value)
  }
}
</script>
