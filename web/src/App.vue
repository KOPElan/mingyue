<template>
  <div class="relative min-h-screen">
    <AmbientBackground />
    <div class="portal-routes relative min-h-screen" :style="{ zIndex: $route.name === 'portal-home' ? portalLayers.desktop : portalLayers.app }">
      <AppLaunch
        page :path="$route.path" :destination="pendingRoute?.path"
        :route-error="!!failedRoute || (needsHome && homeFailed)"
        :waiting-for-home="needsHome && portal.loading"
        :suppressed="!!portal.activeModalAppPath && !pendingRoute && !failedRoute"
        @retry="retryNavigation" @dismiss="dismissError"
      >
        <RouterView />
      </AppLaunch>
    </div>
    <WidgetHost v-if="session.authenticated && widgets.account" :key="widgets.account" />
    <AppWindowModal v-if="session.authenticated" :navigating="!!pendingRoute || !!failedRoute" />
    <StoreAppStatusModal v-if="session.authenticated" />
    <PortalDock v-if="session.authenticated" />
    <CommandPalette v-if="session.authenticated" />
    <AgentTaskLauncher v-if="session.authenticated && (agentTask.prefill || agentTask.notice)" />
    <AppDialog :key="$route.fullPath" />
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { portalLayers } from '@/utils/portalLayers'
import { useKeyboardViewport } from '@/composables/useKeyboardViewport'
import AmbientBackground from '@/components/AmbientBackground.vue'
import AppDialog from '@/components/AppDialog.vue'
import AppLaunch from '@/components/AppLaunch.vue'
import router, { failedRoute, pendingRoute } from '@/router'
import AppWindowModal from '@/components/AppWindowModal.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import PortalDock from '@/components/PortalDock.vue'
import StoreAppStatusModal from '@/components/StoreAppStatusModal.vue'
import ToastContainer from '@/components/ToastContainer.vue'
import WidgetHost from '@/components/widgets/WidgetHost.vue'
import { useWidgetStore } from '@/stores/widgets'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'

useKeyboardViewport()

const AgentTaskLauncher = defineAsyncComponent(() => import('@/components/AgentTaskLauncher.vue'))
const agentTask = useAgentTask()
const widgets = useWidgetStore()
const session = useSessionStore()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const needsHome = computed(() => !portal.apps.length && ['/', '/apps/all', '/system/portal'].includes(router.currentRoute.value.path))
const homeFailed = ref(false)

async function loadHome() {
  homeFailed.value = false
  try {
    await portal.fetchHome()
  } catch {
    homeFailed.value = true
  }
}

function retryNavigation() {
  if (failedRoute.value) void router.push(failedRoute.value.fullPath)
  else void loadHome()
}

function dismissError() {
  failedRoute.value = undefined
  homeFailed.value = false
}

watch(
  () => session.authenticated,
  (isAuthed) => {
    if (isAuthed) {
      void loadHome()
      telemetry.fetchInitialOverview()
      telemetry.connectSSE()
    } else {
      portal.closeModalApp()
      telemetry.disconnectSSE()
    }
  },
  { immediate: true },
)
</script>
