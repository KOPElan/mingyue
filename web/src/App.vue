<template>
  <div class="relative min-h-screen">
    <AmbientBackground />
    <div class="portal-routes relative z-10 min-h-screen">
      <RouterView />
    </div>
    <AppWindowModal v-if="session.authenticated" />
    <StoreAppStatusModal v-if="session.authenticated" />
    <PortalDock v-if="session.authenticated" />
    <CommandPalette v-if="session.authenticated" />
    <AppDialog :key="$route.fullPath" />
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { useKeyboardViewport } from '@/composables/useKeyboardViewport'
import AmbientBackground from '@/components/AmbientBackground.vue'
import AppDialog from '@/components/AppDialog.vue'
import AppWindowModal from '@/components/AppWindowModal.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import PortalDock from '@/components/PortalDock.vue'
import StoreAppStatusModal from '@/components/StoreAppStatusModal.vue'
import ToastContainer from '@/components/ToastContainer.vue'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'

useKeyboardViewport()

const session = useSessionStore()
const portal = usePortalStore()
const telemetry = useTelemetryStore()

watch(
  () => session.authenticated,
  (isAuthed) => {
    if (isAuthed) {
      portal.fetchHome()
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
