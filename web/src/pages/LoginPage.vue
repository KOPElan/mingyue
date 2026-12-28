<template>
  <div class="min-h-screen flex items-center justify-center px-4 py-12 relative">
    <div class="fixed top-4 right-4 z-20">
      <LocaleSwitcher />
    </div>
    <div class="fluent-acrylic my-glass w-full max-w-sm rounded-3xl p-8 border border-white/15 space-y-6">
      <div class="text-center space-y-2">
        <div
          class="keep-light-text mx-auto w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center shadow-lg shadow-blue-500/25"
        >
          <Moon class="w-7 h-7 text-white" />
        </div>
        <h1 class="text-2xl font-semibold text-white tracking-tight">{{ t('login.title') }}</h1>
        <p class="text-xs text-zinc-400">{{ t('login.subtitle') }}</p>
      </div>

      <MyForm :busy="loading" class="gap-4" @submit="submitLogin">
        <MyFormField for-id="login-username" :label="t('login.username')" required v-slot="{ control }">
          <MyInput v-bind="control"
            v-model="username"
            autocomplete="username"
            :placeholder="t('login.usernamePlaceholder')"
          />
        </MyFormField>

        <MyFormField for-id="login-password" :label="t('login.password')" required v-slot="{ control }">
          <MyPasswordInput v-bind="control"
            v-model="password"
            :show-label="t('common.showPassword')" :hide-label="t('common.hidePassword')"
            autocomplete="current-password"
            placeholder="••••••••"
          />
        </MyFormField>

        <MyButton
          type="submit"
          :disabled="loading"
          variant="primary" size="lg" class="w-full font-semibold"
        >
          {{ loading ? t('login.verifying') : t('login.submit') }}
        </MyButton>
      </MyForm>

      <div class="pt-2 border-t border-white/8 text-center">
        <p class="text-[11px] text-zinc-500">
          {{ t('login.forgotHint') }}
          <code class="text-zinc-300">mingyue user reset-password</code>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { MyButton, MyForm, MyPasswordInput, MyFormField, MyInput } from '@mingyue-ui/vue'
import { ref } from 'vue'
import { Moon } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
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
    toast.error(err instanceof Error ? err.message : t('login.failed'))
  } finally {
    loading.value = false
  }
}
</script>
