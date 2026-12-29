<template>
  <div class="relative min-h-screen">
    <AmbientBackground />
    <div class="portal-routes relative min-h-screen" :style="{ zIndex: $route.name === 'portal-home' ? portalLayers.desktop : portalLayers.app }">
      <RouterView />
    </div>
    <FloatingNote v-if="session.authenticated" />
    <AppWindowModal v-if="session.authenticated" />
    <StoreAppStatusModal v-if="session.authenticated" />
    <PortalDock v-if="session.authenticated" />
    <CommandPalette v-if="session.authenticated" />
    <AgentTaskLauncher v-if="session.authenticated && (agentTask.prefill || agentTask.notice)" />
    <AppDialog :key="$route.fullPath" />
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, watch } from 'vue'
import { portalLayers } from '@/utils/portalLayers'
import { useKeyboardViewport } from '@/composables/useKeyboardViewport'
import AmbientBackground from '@/components/AmbientBackground.vue'
import AppDialog from '@/components/AppDialog.vue'
import AppWindowModal from '@/components/AppWindowModal.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import PortalDock from '@/components/PortalDock.vue'
import StoreAppStatusModal from '@/components/StoreAppStatusModal.vue'
import ToastContainer from '@/components/ToastContainer.vue'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'

useKeyboardViewport()

const AgentTaskLauncher = defineAsyncComponent(() => import('@/components/AgentTaskLauncher.vue'))
const agentTask = useAgentTask()
const FloatingNote = defineAsyncComponent(() => import('@/components/notes/FloatingNote.vue'))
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
