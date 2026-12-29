<template>
  <div :key="attempt" class="contents" :class="{ 'app-launch-pending': !!initial || waitingForHome }"
    :aria-busy="(visible && !failed) || undefined">
    <slot v-if="page" />
    <Suspense v-else @pending="importing = true" @resolve="importing = false">
      <slot />
    </Suspense>
  </div>
  <Teleport to="body" :disabled="!page">
    <div v-if="visible && !suppressed" class="app-launch-status flex items-center justify-center pointer-events-none"
      :class="page ? 'fixed inset-0 z-50' : 'absolute inset-x-0 top-[68px] bottom-4'">
      <MyPanel v-if="failed" role="alert" class="flex flex-wrap items-center justify-center gap-3 mx-3 p-4 rounded-2xl pointer-events-auto">
        <span class="text-sm text-fg">{{ t('window.loadFailed') }}</span>
        <MyButton size="sm" variant="secondary" @click="retry">{{ t('window.retry') }}</MyButton>
        <MyButton v-if="routeError" size="sm" variant="ghost" @click="emit('dismiss')">{{ t('common.close') }}</MyButton>
      </MyPanel>
      <MyLoading v-else :label="label" :class="{ 'my-glass !rounded-full px-2': page }" />
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onErrorCaptured, ref } from 'vue'
import { MyButton, MyLoading, MyPanel } from '@mingyue-ui/vue'
import { provideAppLaunch } from '@/composables/useAppLaunch'
import { useI18n } from '@/i18n'
import { getCoreApp } from '@/utils/coreApps'

const props = defineProps<{
  path: string
  page?: boolean
  suppressed?: boolean
  destination?: string
  routeError?: boolean
  waitingForHome?: boolean
}>()
const emit = defineEmits<{ retry: []; dismiss: [] }>()
const { t } = useI18n()
const initial = provideAppLaunch()
const importing = ref(false)
const importFailed = ref(false)
const attempt = ref(0)
const failed = computed(() => !props.destination && (props.routeError || importFailed.value || !!initial.value?.failed))
const visible = computed(() => !!props.destination || props.waitingForHome || importing.value || !!initial.value || failed.value)
const label = computed(() => {
  const path = props.destination || props.path
  const pageTitle = path === '/' ? 'layout.portalHome' : path.startsWith('/system/') ? 'layout.systemSettings' : null
  const key = getCoreApp(path)?.titleKey ?? pageTitle
  return key ? t('window.loading', { title: t(key) }) : t('common.loading')
})

onErrorCaptured(() => {
  if (importing.value) {
    importFailed.value = true
    return false
  }
})

function retry() {
  if (props.routeError) return emit('retry')
  importFailed.value = false
  initial.value = undefined
  attempt.value++
}
</script>

<style>
/* Keep dimensions for terminals, virtual lists and scroll restoration. Keep
   window controls and the full-page back button usable on a slow connection. */
.my-window-shell .app-launch-pending,
.portal-routes > .app-launch-pending .my-app-shell-main,
.portal-routes > .app-launch-pending .my-split-shell main {
  visibility: hidden;
}
</style>
