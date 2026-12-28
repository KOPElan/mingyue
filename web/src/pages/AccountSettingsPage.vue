<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 当前管理员账户概览 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-3">
      <template #header>
        <div>
          <h2 class="text-lg font-semibold text-white">{{ t('account.title') }}</h2>
          <p class="text-xs text-zinc-400 mt-0.5">{{ t('account.subtitle') }}</p>
        </div>
      </template>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs pt-1">
        <MyPanel sub class="rounded-xl px-4 py-3 space-y-1">
          <div class="text-zinc-400">{{ t('account.currentUser') }}</div>
          <div class="text-sm font-semibold text-sky-300 font-mono">
            {{ session.user?.username || '-' }}
          </div>
        </MyPanel>
        <MyPanel sub class="rounded-xl px-4 py-3 space-y-1">
          <div class="text-zinc-400">{{ t('account.displayName') }}</div>
          <div class="text-sm font-semibold text-white">
            {{ session.user?.display_name || session.user?.username || '-' }}
          </div>
        </MyPanel>
      </div>
    </MyCard>

    <!-- 修改管理员登录密码 -->
    <MyForm :busy="savingPwd" class="my-panel rounded-2xl p-6 gap-4" @submit="saveNewPassword">
      <div>
        <h3 class="text-base font-semibold text-white">{{ t('account.changePwdTitle') }}</h3>
        <p class="text-xs text-zinc-400 mt-0.5">{{ t('account.changePwdDesc') }}</p>
      </div>

      <div class="space-y-3 max-w-md">
        <MyFormField for-id="account-currentPwd" :label="t('account.currentPwd')" required v-slot="{ control }">
          <MyPasswordInput v-bind="control"
            v-model="pwdForm.currentPassword"
            autocomplete="current-password"
            :show-label="t('common.showPassword')" :hide-label="t('common.hidePassword')"
          />
        </MyFormField>
        <MyFormField for-id="account-newPwd" :label="t('account.newPwd')" required v-slot="{ control }">
          <MyPasswordInput v-bind="control"
            v-model="pwdForm.newPassword"
            autocomplete="new-password"
            :show-label="t('common.showPassword')" :hide-label="t('common.hidePassword')"
            minlength="8"
          />
        </MyFormField>
      </div>

      <div class="pt-2">
        <MyButton
          type="submit"
          :disabled="savingPwd"
          variant="primary" size="lg"
        >
          {{ savingPwd ? t('common.submitting') : t('account.updatePwdBtn') }}
        </MyButton>
      </div>
    </MyForm>

    <!-- 个人访问令牌 (PAT) -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div>
          <h3 class="text-base font-semibold text-white">{{ t('pat.title') }}</h3>
          <p class="text-xs text-zinc-400 mt-0.5">{{ t('pat.subtitle') }}</p>
        </div>
      </template>

      <!-- 新签发令牌明文一次性展示条 -->
      <div
        v-if="newlyCreatedToken"
        class="rounded-xl bg-emerald-500/15 border border-emerald-400/30 p-4 space-y-2"
      >
        <div class="text-xs font-semibold text-emerald-200">{{ t('pat.createdBannerTitle') }}</div>
        <div class="flex items-center justify-between gap-2 rounded-lg bg-[#090c14] border border-white/10 px-3 py-2">
          <code class="text-xs font-mono text-emerald-300 break-all">{{ newlyCreatedToken }}</code>
          <MyButton variant="secondary" size="xs" class="shrink-0" @click="copyToken(newlyCreatedToken)">
            <Copy class="w-3.5 h-3.5" />
            <span>{{ t('common.copy') }}</span>
          </MyButton>
        </div>
      </div>

      <MyForm :busy="creatingToken" class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end" @submit="createToken">
        <MyFormField for-id="pat-nameLabel" :label="t('pat.nameLabel')" required class="sm:col-span-4" v-slot="{ control }">
          <MyInput v-bind="control"
            v-model="patForm.name"
            :placeholder="t('pat.namePlaceholder')"
            size="sm"
          />
        </MyFormField>
        <MyFormField for-id="pat-scopeLabel" :label="t('pat.scopeLabel')" class="sm:col-span-4">
          <MySelect id="pat-scopeLabel" v-model="patForm.scope" data-size="sm">
            <option value="anydrop">{{ t('pat.scopeAnydrop') }}</option>
            <option value="readonly">{{ t('pat.scopeReadonly') }}</option>
            <option value="full">{{ t('pat.scopeFull') }}</option>
          </MySelect>
        </MyFormField>
        <MyFormField v-slot="{ control }" for-id="pat-expireLabel" :label="t('pat.expireLabel')" class="sm:col-span-2">
          <MyInput
            v-bind="control"
            v-model.number="patForm.expire_days"
            type="number"
            min="0"
            max="3650"
            size="sm" class="font-mono"
          />
        </MyFormField>
        <div class="sm:col-span-2">
          <MyButton type="submit" :disabled="creatingToken" variant="primary" size="sm" class="w-full">
            {{ creatingToken ? t('pat.creating') : t('pat.createBtn') }}
          </MyButton>
        </div>
      </MyForm>

      <MyEmptyState v-if="tokens.length === 0" title="" :description="t('pat.empty')" />

      <div v-else class="space-y-2 pt-1">
        <MyPanel sub
          v-for="tok in tokens"
          :key="tok.id"
          class="rounded-xl px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2 text-xs"
        >
          <div class="min-w-0 space-y-0.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-semibold text-white">{{ tok.name }}</span>
              <code class="px-2 py-0.5 rounded bg-white/8 text-sky-300 font-mono text-[11px]">{{ tok.token_prefix }}…</code>
              <span class="px-2 py-0.5 rounded-full bg-white/8 text-zinc-300 text-[10px] uppercase">{{ tok.scope }}</span>
            </div>
            <div class="text-[11px] text-zinc-400 flex flex-wrap gap-x-3">
              <span>{{ tok.last_used_at ? t('pat.lastUsed', { time: formatTime(tok.last_used_at) }) : t('pat.neverUsed') }}</span>
              <span>{{ tok.expires_at ? t('pat.expires', { time: formatTime(tok.expires_at) }) : t('pat.neverExpires') }}</span>
            </div>
          </div>

          <MyButton variant="danger" size="xs" @click="revokeToken(tok)">
            {{ t('pat.revoke') }}
          </MyButton>
        </MyPanel>
      </div>
    </MyCard>

    <!-- CLI 应急重置提示 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 gap-2.5">
      <template #header>
        <div class="text-sm font-medium text-white">{{ t('account.resetTitle') }}</div>
      </template>
      <p class="text-xs text-zinc-400 leading-relaxed">
        {{ t('account.resetDesc') }}
      </p>
      <div class="flex items-center justify-between gap-2 rounded-xl bg-[#090c14] border border-white/10 px-3.5 py-2.5">
        <code class="text-xs font-mono text-sky-300 truncate">{{ resetCmd }}</code>
        <MyButton
          variant="secondary" size="xs" class="shrink-0 keep-light-text"
          @click="copyResetCmd"
        >
          <Copy class="w-3.5 h-3.5" />
          <span>{{ t('common.copy') }}</span>
        </MyButton>
      </div>
    </MyCard>
  </div>
</template>

<script setup lang="ts">
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyForm, MyPasswordInput, MyCard, MyEmptyState, MyFormField, MyInput, MyPanel, MySelect } from '@mingyue-ui/vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { Copy } from 'lucide-vue-next'
import { apiClient, extractApiError, type APIToken } from '@/api/client'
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

const tokens = ref<APIToken[]>([])
const creatingToken = ref(false)
const newlyCreatedToken = ref('')
const patForm = reactive({
  name: '',
  scope: 'anydrop' as 'anydrop' | 'readonly' | 'full',
  expire_days: 0,
})

async function loadTokens() {
  const { data } = await apiClient.GET('/api/v1/auth/tokens')
  if (data?.tokens) {
    tokens.value = data.tokens
  }
}

async function createToken() {
  creatingToken.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/auth/tokens', {
      body: {
        name: patForm.name,
        scope: patForm.scope,
        expire_days: patForm.expire_days,
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    newlyCreatedToken.value = data.raw_token
    patForm.name = ''
    await loadTokens()
  } finally {
    creatingToken.value = false
  }
}

async function revokeToken(tok: APIToken) {
  if (!(await confirmAction(t('pat.confirmRevoke', { name: tok.name })))) return
  const { error } = await apiClient.DELETE('/api/v1/auth/tokens/{id}', {
    params: { path: { id: tok.id } },
  })
  if (error) {
    toast.error(extractApiError(error))
    return
  }
  toast.success(t('pat.revoked'))
  await loadTokens()
}

async function copyToken(raw: string) {
  const ok = await copyToClipboard(raw)
  if (ok) toast.success(t('common.copied'))
  else toast.info(raw)
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

onMounted(() => {
  void loadTokens()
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
