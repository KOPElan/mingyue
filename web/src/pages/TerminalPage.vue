<template>
  <div :class="inAppModal ? 'flex-1 h-full min-h-0 flex flex-col gap-3' : 'space-y-4'">
    <!-- 明文 HTTP 风险温和提示（仅在局域网非 HTTPS 且非 localhost 时展示） -->
    <div
      v-if="showHttpWarning"
      class="rounded-2xl bg-amber-500/12 border border-amber-400/30 px-4 py-3 flex items-center justify-between gap-3 text-xs text-amber-200"
    >
      <div class="flex items-center gap-2.5 min-w-0">
        <ShieldAlert class="w-4 h-4 text-amber-300 shrink-0" />
        <span>
          {{ t('term.httpWarn') }}
        </span>
      </div>
      <MyButton
        variant="ghost" size="xs" class="!text-amber-300 hover:!bg-amber-400/15 shrink-0"
        @click="httpWarningDismissed = true"
      >
        {{ t('term.gotIt') }}
      </MyButton>
    </div>

    <!-- 未解锁门禁态 -->
    <AppFeatureGate
      v-if="initialized && !status.enabled"
      :icon="TerminalIcon" :feature="terminalFeature"
      :title="t('gate.lockedTitle', { name: t('feat.terminal.title') })"
      :description="t('gate.terminalInstructions')" :details-label="t('term.boundaryTitle')"
      :command="status.enable_command" :refresh="loadStatus"
    >
      <p class="leading-relaxed">{{ t('term.boundaryDesc') }}</p>
      <MyPanel sub class="rounded-xl !border-emerald-400/25 p-3.5 space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="font-semibold text-emerald-300">{{ t('term.mode1Title') }}</span>
          <span class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-300">{{ t('term.mode1Badge') }}</span>
        </div>
        <p>{{ t('term.mode1Desc') }}</p>
      </MyPanel>
      <MyPanel sub class="rounded-xl !border-amber-400/25 p-3.5 space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="font-semibold text-amber-200">{{ t('term.mode2Title') }}</span>
          <span class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300">{{ t('term.mode2Badge') }}</span>
        </div>
        <p>{{ t('term.mode2Desc') }}</p>
        <FeatureCommand :command="status.enable_sudo_command" compact />
      </MyPanel>
    </AppFeatureGate>

    <!-- 已解锁：全宽多标签仿真终端工作台 -->
    <template v-else-if="initialized">
      <MyPanel as="section"
        class="rounded-2xl overflow-hidden flex flex-col"
        :class="inAppModal ? 'flex-1 min-h-0' : ''"
      >
        <!-- 顶部多标签与工具栏 -->
        <div class="shrink-0 px-3 py-2.5 bg-[var(--my-canvas-sub)] border-b border-[var(--my-canvas-border)] flex flex-wrap items-center justify-between gap-2">
          <!-- 左侧多标签 -->
          <div class="flex items-center gap-1.5 overflow-x-auto max-w-full">
            <div
              v-for="tab in tabs"
              :key="tab.id"
              class="group flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs cursor-pointer transition-colors shrink-0 border"
              :class="
                activeTabId === tab.id
                  ? 'bg-white/12 border-sky-400/40 text-white font-medium'
                  : 'bg-white/4 border-transparent text-zinc-400 hover:bg-white/8 hover:text-zinc-200'
              "
              @click="selectTab(tab.id)"
            >
              <span
                class="w-2 h-2 rounded-full shrink-0"
                :class="{
                  'bg-emerald-400 shadow-[0_0_6px_#34d399]': tab.state === 'connected',
                  'bg-amber-400 animate-pulse': tab.state === 'connecting',
                  'bg-rose-400': tab.state === 'closed' || tab.state === 'error',
                }"
              />
              <span>{{ t('term.tabTitle', { number: tab.id }) }}</span>
              <span class="inline-flex -my-1 -mx-1" @click.stop>
                <AppWidgetButton kind="terminal" :target="tab.widgetTarget"
                  :label="t('widget.terminalMove') + ' · ' + t('term.tabTitle', { number: tab.id })"
                  :handoff="detachTab" />
              </span>
              <button
                type="button"
                :title="t('term.closeTab')" :aria-label="t('term.closeTab')"
                class="p-0.5 rounded-full hover:bg-white/15 text-zinc-400 hover:text-white transition-colors"
                @click.stop="closeTab(tab.id)"
              >
                <X class="w-3 h-3" />
              </button>
            </div>

            <MyButton
              :disabled="sessionCount >= status.max_sessions || !status.supported"
              variant="secondary" size="sm" class="shrink-0"
              :title="sessionCount >= status.max_sessions ? t('term.limit', { max: status.max_sessions }) : t('term.openNew')"
              @click="createTab"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>{{ t('term.newTab', { current: sessionCount, max: status.max_sessions }) }}</span>
            </MyButton>
          </div>

          <!-- 右侧状态与快捷控制 -->
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <!-- 实时内核 sudo 状态徽章 -->
            <button
              type="button"
              class="px-2.5 py-1 rounded-full text-[11px] font-medium inline-flex items-center gap-1.5 transition-colors"
              :class="
                status.allow_sudo
                  ? 'bg-amber-500/15 text-amber-200 ring-1 ring-amber-400/35 hover:bg-amber-500/25'
                  : 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30 hover:bg-emerald-500/25'
              "
              :title="
                status.allow_sudo
                  ? t('term.restrictHint')
                  : t('term.allowHint')
              "
              @click="copyCmd(status.allow_sudo ? status.enable_command : status.enable_sudo_command)"
            >
              <span>{{ status.allow_sudo ? t('appSet.termSudo') : t('appSet.termRestricted') }}</span>
            </button>

            <span v-if="status.os_user" class="hidden md:inline text-[11px] font-mono text-zinc-400 px-2 py-1 rounded-lg bg-white/5">
              {{ status.os_user }} · {{ status.shell }}
            </span>

            <MyButton v-for="item in floating" :key="item.target" variant="secondary" size="sm" @click="takeBack(item.target)">
              <PanelBottomOpen class="size-3.5" />{{ t('widget.terminalReturn') }}
              <span v-if="floating.length > 1">· {{ item.label }}</span>
            </MyButton>

            <!-- 字体大小调节 -->
            <div class="inline-flex items-center gap-0.5 rounded-full bg-[var(--my-ctrl-bg)] border border-[var(--my-ctrl-border)] p-0.5">
              <MyButton
                variant="ghost" size="icon-xs" class="text-[11px]"
                :title="t('term.smaller')"
                @click="adjustFontSize(-1)"
              >
                A-
              </MyButton>
              <span class="px-1 text-[11px] font-mono text-zinc-400 tabular-nums">{{ fontSize }}</span>
              <MyButton
                variant="ghost" size="icon-xs" class="text-[11px]"
                :title="t('term.larger')"
                @click="adjustFontSize(1)"
              >
                A+
              </MyButton>
            </div>

            <MyButton
              variant="secondary" size="sm"
              :disabled="!activeTab" @click="activeTab?.clear()"
            >
              <Eraser class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">{{ t('term.clearScreen') }}</span>
            </MyButton>

            <MyButton
              variant="secondary" size="sm"
              :disabled="!activeTab" @click="reconnectActiveTab"
            >
              <RotateCw class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">{{ t('term.reconnect') }}</span>
            </MyButton>

            <MyButton
              v-if="!inAppModal"
              variant="secondary" size="icon-sm"
              :title="expanded ? t('term.restore') : t('term.maximize')"
              @click="toggleExpanded"
            >
              <Minimize2 v-if="expanded" class="w-3.5 h-3.5" />
              <Maximize2 v-else class="w-3.5 h-3.5" />
            </MyButton>
          </div>
        </div>

        <!-- 平台不支持提示 (Windows 本地开发调试) -->
        <div
          v-if="!status.supported"
          class="p-12 text-center space-y-2 keep-light-text app-code-surface"
        >
          <p class="text-sm font-medium text-amber-200">{{ t('term.linuxOnlyTitle') }}</p>
          <p class="text-xs text-zinc-400">
            {{ t('term.linuxOnlyDesc') }}
          </p>
        </div>

        <!-- 无活跃标签空状态 -->
        <div
          v-else-if="tabs.length === 0"
          class="keep-light-text app-code-surface overflow-y-auto flex flex-col items-center justify-center gap-3 text-center px-6"
          :class="inAppModal ? 'flex-1 min-h-0' : ''"
          :style="inAppModal ? undefined : { height: terminalHeight }"
        >
          <TerminalIcon class="w-10 h-10 text-zinc-600" />
          <p class="text-sm text-zinc-400">
            {{ t(!hasWidget ? 'term.noTabs' : sessions.floating.size ? 'widget.terminalFloating' : 'widget.terminalRestore') }}
          </p>
          <MyButton :disabled="sessionCount >= status.max_sessions"
            variant="primary"
            @click="createTab"
          >
            <Plus class="w-4 h-4" />
            <span>{{ t('term.openNew') }}</span>
          </MyButton>
        </div>

        <!-- xterm.js 终端渲染画布（多标签保活容器） -->
        <div
          v-else
          class="relative keep-light-text app-code-surface w-full overflow-hidden"
          :class="inAppModal ? 'flex-1 min-h-0' : ''"
          :style="inAppModal ? undefined : { height: terminalHeight }"
        >
          <TerminalViewport
            v-for="tab in tabs"
            v-show="activeTabId === tab.id"
            :key="tab.id"
            :session="tab"
          />
        </div>

        <!-- 底部状态栏 -->
        <div class="terminal-status shrink-0 px-4 py-2 bg-black/40 border-t border-white/8 flex flex-wrap items-center justify-between gap-2 text-[11px] text-zinc-400">
          <div class="flex items-center gap-3">
            <span>{{ t('term.copyShortcutHint') }}</span>
            <span class="hidden sm:inline">{{ t('term.idleHint', { mins: Math.round(status.idle_timeout_sec / 60) }) }}</span>
          </div>
          <div v-if="activeTab" class="font-mono">
            <span v-if="activeTab.state === 'connected'" class="text-emerald-400">{{ t('term.connected') }}</span>
            <span v-else-if="activeTab.state === 'connecting'" class="text-amber-300">{{ t('term.connecting') }}</span>
            <span v-else class="text-rose-300">○ {{ activeTab.closeReason || t('term.disconnected') }}</span>
          </div>
        </div>
      </MyPanel>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { MyButton, MyPanel } from '@mingyue-ui/vue'
import { computed, inject, nextTick, onUnmounted, reactive, ref, watch } from 'vue'
import {
  Eraser,
  Maximize2,
  Minimize2,
  PanelBottomOpen,
  Plus,
  RotateCw,
  ShieldAlert,
  Terminal as TerminalIcon,
  X,
} from 'lucide-vue-next'
import TerminalViewport from '@/components/TerminalViewport.vue'
import AppWidgetButton from '@/components/AppWidgetButton.vue'
import { useWidgetStore } from '@/stores/widgets'
import { useTerminalSessions } from '@/stores/terminalSessions'
import type { TerminalSession } from '@/utils/terminalSession'

import { apiClient, extractApiError } from '@/api/client'
import FeatureCommand from '@/components/FeatureCommand.vue'
import AppFeatureGate from '@/components/AppFeatureGate.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()

const sessions = useTerminalSessions()
const widgets = useWidgetStore()
const floating = computed(() => widgets.items.filter(item => item.kind === 'terminal').map(({ target }, i) => {
  const tab = sessions.floating.get(target)
  return { target, label: tab ? t('term.tabTitle', { number: tab.id }) : '#' + (i + 1) }
}))
const hasWidget = computed(() => floating.value.length > 0)
const inAppModal = inject<boolean>('inAppModal', false)
const telemetry = useTelemetryStore()
const toast = useToastStore()

const initialized = ref(false)
const status = reactive({
  enabled: false,
  supported: true,
  allow_sudo: false,
  os_user: '',
  shell: '',
  home_dir: '',
  active_sessions: 0,
  max_sessions: 4,
  idle_timeout_sec: 1800,
  enable_command: 'sudo mingyue feature enable terminal',
  enable_sudo_command: 'sudo mingyue feature enable terminal --allow-sudo',
  disable_command: 'sudo mingyue feature disable terminal',
})

const terminalFeature = computed(() => telemetry.features.find((f) => f.id === 'terminal') ?? null)

const httpWarningDismissed = ref(false)
const showHttpWarning = computed(() => {
  if (httpWarningDismissed.value) return false
  const host = window.location.hostname
  const isLocal = host === 'localhost' || host === '127.0.0.1' || host === '::1'
  return window.location.protocol === 'http:' && !isLocal
})

const fontSize = ref(14)
const expanded = ref(false)
const terminalHeight = computed(() => (expanded.value ? 'calc(100dvh - 185px)' : 'calc(100dvh - 245px)'))

const tabs = ref<TerminalSession[]>([])
const sessionCount = computed(() => tabs.value.length + sessions.floating.size)
const activeTabId = ref<number | null>(null)
const activeTab = computed(() => tabs.value.find((t) => t.id === activeTabId.value) ?? null)

async function copyCmd(cmd: string) {
  const ok = await copyToClipboard(cmd)
  if (ok) {
    toast.success(t('term.copiedCommand', { cmd }))
  } else {
    toast.info(t('term.manualCopy', { cmd }))
  }
}

let statusRequest = 0
async function loadStatus() {
  const autoStart = !initialized.value && !hasWidget.value
  const request = ++statusRequest
  try {
    const [, { data, error }] = await Promise.all([telemetry.fetchFeatures(), apiClient.GET('/api/v1/terminal/status')])
    if (request !== statusRequest) return
    if (error || !data) {
      toast.error(extractApiError(error, t('term.statusError')))
      return false
    }
    Object.assign(status, data)
  } finally {
    // Leave the loading branch before createTab waits for its DOM ref.
    if (request === statusRequest) initialized.value = true
  }

  if (!status.enabled || !status.supported) {
    disposeAllTabs()
    sessions.disconnect()
  } else if (sessions.returns.length) {
    sessions.returns.forEach(takeBack)
  } else if (autoStart && !tabs.value.length && !hasWidget.value) {
    await createTab()
  }
}

async function createTab() {
  if (!sessions.account || !status.enabled || !status.supported) return
  if (sessionCount.value >= status.max_sessions) {
    toast.info(t('term.limit', { max: status.max_sessions }))
    return
  }
  const tab = sessions.create(fontSize.value)
  tabs.value.push(tab)
  activeTabId.value = tab.id
  await nextTick()
  await tab.connect()
}

function disposeAllTabs() {
  for (const tab of tabs.value) tab.dispose()
  tabs.value = []
  activeTabId.value = null
}

function selectTab(id: number) {
  activeTabId.value = id
  nextTick(() => activeTab.value?.fit(true))
}

function removeTab(id: number) {
  const idx = tabs.value.findIndex(tab => tab.id === id)
  if (idx < 0) return
  const [removed] = tabs.value.splice(idx, 1)
  if (activeTabId.value === id) {
    const next = tabs.value[Math.max(0, idx - 1)]
    if (next) selectTab(next.id)
    else activeTabId.value = null
  }
  return removed
}

function closeTab(id: number) {
  removeTab(id)?.dispose()
}

// Return true only when the window itself can close. Moving a background tab
// must neither select it nor dispose the rest of the page's sessions.
function detachTab(target: string) {
  const tab = tabs.value.find(item => item.widgetTarget === target)
  if (!tab || !status.enabled || !status.supported || terminalFeature.value?.enabled === false) return false
  if (!sessions.detach(tab)) return false
  removeTab(tab.id)
  return !tabs.value.length
}

function takeBack(target: string) {
  if (!initialized.value || !status.enabled || !status.supported) return
  const tab = sessions.takeBack(target, fontSize.value)
  if (!tab) return
  if (!tabs.value.length) fontSize.value = tab.fontSize
  else if (tab.fontSize !== fontSize.value) tab.setFontSize(fontSize.value)
  tabs.value.push(tab)
  selectTab(tab.id)
}

async function reconnectActiveTab() {
  if (!sessions.account || !status.enabled || !status.supported) return
  await activeTab.value?.connect(true)
}

function adjustFontSize(delta: number) {
  const next = Math.min(22, Math.max(11, fontSize.value + delta))
  if (next === fontSize.value) return
  fontSize.value = next
  for (const tab of tabs.value) tab.setFontSize(next)
}

function toggleExpanded() {
  expanded.value = !expanded.value
  nextTick(() => activeTab.value?.fit(true))
}

watch(() => sessions.returns, requested => requested.forEach(takeBack))
watch(() => sessions.account, () => {
  ++statusRequest
  disposeAllTabs()
  initialized.value = false
}, { flush: 'sync' })
watch(() => telemetry.featuresTick, () => { void loadStatus() })

onAppLaunch(loadStatus)
onUnmounted(() => {
  statusRequest++
  disposeAllTabs()
})
</script>
