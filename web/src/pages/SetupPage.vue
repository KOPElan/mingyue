<template>
  <div class="min-h-screen flex items-center justify-center px-4 py-12 relative">
    <div class="fixed top-4 right-4 z-20">
      <LocaleSwitcher />
    </div>
    <div class="fluent-acrylic my-glass w-full max-w-md rounded-3xl p-8 border border-white/15 space-y-6">
      <div class="text-center space-y-2">
        <div
          class="keep-light-text mx-auto w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center shadow-lg shadow-blue-500/25"
        >
          <Sparkles class="w-7 h-7 text-white" />
        </div>
        <h1 class="text-2xl font-semibold text-white tracking-tight">{{ t('setup.title') }}</h1>
        <p class="text-xs text-zinc-400 leading-relaxed">
          {{ t('setup.subtitle') }}
        </p>
      </div>

      <MyForm :busy="loading" class="gap-4" @submit="submitSetup">
        <MyFormField for-id="setup-portalTitle" :label="t('setup.portalTitle')">
          <MyInput
            id="setup-portalTitle"
            v-model="form.portalTitle"
            placeholder="MingYue Portal"
          />
        </MyFormField>

        <div class="grid grid-cols-2 gap-3">
          <MyFormField for-id="setup-adminUsername" :label="t('setup.adminUsername')" required v-slot="{ control }">
            <MyInput v-bind="control"
              v-model="form.username"
              minlength="2"
              placeholder=""
            />
          </MyFormField>
          <MyFormField for-id="setup-displayName" :label="t('setup.displayName')">
            <MyInput
              id="setup-displayName"
              v-model="form.displayName"
              placeholder=""
            />
          </MyFormField>
        </div>

        <MyFormField for-id="setup-password" :label="t('setup.password')" required v-slot="{ control }">
          <MyPasswordInput v-bind="control"
            v-model="form.password"
            autocomplete="new-password"
            :show-label="t('common.showPassword')" :hide-label="t('common.hidePassword')"
            minlength="8"
            placeholder="••••••••"
          />
        </MyFormField>

        <MyFormField for-id="setup-confirmPassword" :label="t('setup.confirmPassword')" required v-slot="{ control }">
          <MyPasswordInput v-bind="control"
            v-model="form.confirmPassword"
            autocomplete="new-password"
            :show-label="t('common.showPassword')" :hide-label="t('common.hidePassword')"
            minlength="8"
            placeholder="••••••••"
          />
        </MyFormField>

        <MyButton
          type="submit"
          :disabled="loading"
          variant="primary" size="lg" class="w-full font-semibold"
        >
          {{ loading ? t('setup.submitting') : t('setup.submit') }}
        </MyButton>
      </MyForm>
    </div>
  </div>
</template>

<script setup lang="ts">
import { MyButton, MyForm, MyPasswordInput, MyFormField, MyInput } from '@mingyue-ui/vue'
import { reactive, ref } from 'vue'
import { Sparkles } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const session = useSessionStore()
const toast = useToastStore()
const loading = ref(false)

const form = reactive({
  portalTitle: '明月Portal',
  username: 'admin',
  displayName: '',
  password: '',
  confirmPassword: '',
})

async function submitSetup() {
  if (form.password !== form.confirmPassword) {
    toast.error(t('setup.passwordMismatch'))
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
    toast.success(t('setup.success'))
    router.replace('/')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('setup.failed'))
  } finally {
    loading.value = false
  }
}
</script>
