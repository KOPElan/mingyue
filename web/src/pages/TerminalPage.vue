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

    <!-- 初始加载态 -->
    <AppLoadingState v-if="!initialized" :fill="inAppModal" />

    <!-- 未解锁门禁态 -->
    <template v-else-if="!status.enabled">
      <div class="grid grid-cols-1 lg:grid-cols-[1.2fr_1fr] gap-5 items-start">
        <FeatureGateCard v-if="terminalFeature" :feature="terminalFeature" @probed="loadStatus" />

        <!-- 两种权限模式显式指引卡片 -->
        <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 gap-4">
          <template #header>
            <div class="space-y-1">
              <h3 class="text-base font-semibold text-white flex items-center gap-2">
                <TerminalIcon class="w-4 h-4 my-accent-text" />
                <span>{{ t('term.boundaryTitle') }}</span>
              </h3>
              <p class="text-xs text-zinc-400 leading-relaxed">
                {{ t('term.boundaryDesc') }}
              </p>
            </div>
          </template>

          <div class="space-y-3">
            <MyPanel sub class="rounded-xl !border-emerald-400/25 p-3.5 space-y-2">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-emerald-300">{{ t('term.mode1Title') }}</span>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-300">{{ t('term.mode1Badge') }}</span>
              </div>
              <p class="text-[11px] text-zinc-400">
                {{ t('term.mode1Desc') }}
              </p>
              <div class="flex items-center justify-between gap-2 rounded-lg keep-light-text app-code-surface border border-white/10 px-3 py-2">
                <code class="text-xs font-mono text-sky-300 truncate">{{ status.enable_command }}</code>
                <MyButton
                  variant="secondary" size="xs" class="shrink-0 keep-light-text"
                  @click="copyCmd(status.enable_command)"
                >
                  <Copy class="w-3 h-3" />
                  <span>{{ t('common.copy') }}</span>
                </MyButton>
              </div>
            </MyPanel>

            <MyPanel sub class="rounded-xl !border-amber-400/25 p-3.5 space-y-2">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-amber-200">{{ t('term.mode2Title') }}</span>
                <span class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300">{{ t('term.mode2Badge') }}</span>
              </div>
              <p class="text-[11px] text-zinc-400">
                {{ t('term.mode2Desc') }}
              </p>
              <div class="flex items-center justify-between gap-2 rounded-lg keep-light-text app-code-surface border border-white/10 px-3 py-2">
                <code class="text-xs font-mono text-amber-200 truncate">{{ status.enable_sudo_command }}</code>
                <MyButton
                  variant="secondary" size="xs" class="shrink-0 keep-light-text"
                  @click="copyCmd(status.enable_sudo_command)"
                >
                  <Copy class="w-3 h-3" />
                  <span>{{ t('common.copy') }}</span>
                </MyButton>
              </div>
            </MyPanel>
          </div>
        </MyCard>
      </div>
    </template>

    <!-- 已解锁：全宽多标签仿真终端工作台 -->
    <template v-else>
      <MyPanel as="section"
        class="rounded-2xl overflow-hidden flex flex-col"
        :class="inAppModal ? 'flex-1 min-h-0' : ''"
      >
        <!-- 顶部多标签与工具栏 -->
        <div class="px-3 py-2.5 bg-[var(--my-canvas-sub)] border-b border-[var(--my-canvas-border)] flex flex-wrap items-center justify-between gap-2">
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
              :disabled="tabs.length >= status.max_sessions || !status.supported"
              variant="secondary" size="sm" class="shrink-0"
              :title="tabs.length >= status.max_sessions ? t('term.limit', { max: status.max_sessions }) : t('term.openNew')"
              @click="createTab"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>{{ t('term.newTab', { current: tabs.length, max: status.max_sessions }) }}</span>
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
              @click="clearActiveTab"
            >
              <Eraser class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">{{ t('term.clearScreen') }}</span>
            </MyButton>

            <MyButton
              variant="secondary" size="sm"
              @click="reconnectActiveTab"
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
          class="keep-light-text app-code-surface flex flex-col items-center justify-center gap-3 text-center px-6"
          :class="inAppModal ? 'flex-1 min-h-[320px]' : ''"
          :style="inAppModal ? undefined : { height: terminalHeight }"
        >
          <TerminalIcon class="w-10 h-10 text-zinc-600" />
          <p class="text-sm text-zinc-400">{{ t('term.noTabs') }}</p>
          <MyButton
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
          ref="viewportRef"
          class="relative keep-light-text app-code-surface w-full overflow-hidden"
          :class="inAppModal ? 'flex-1 min-h-[320px]' : ''"
          :style="inAppModal ? undefined : { height: terminalHeight }"
        >
          <div
            v-for="tab in tabs"
            v-show="activeTabId === tab.id"
            :key="tab.id"
            :ref="(el) => setContainerRef(tab.id, el as HTMLElement | null)"
            class="w-full h-full p-2.5"
          />
        </div>

        <!-- 底部状态栏 -->
        <div class="px-4 py-2 bg-black/40 border-t border-white/8 flex flex-wrap items-center justify-between gap-2 text-[11px] text-zinc-400">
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
import { MyButton, MyCard, MyPanel } from '@mingyue-ui/vue'
import { computed, inject, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import {
  Copy,
  Eraser,
  Maximize2,
  Minimize2,
  Plus,
  RotateCw,
  ShieldAlert,
  Terminal as TerminalIcon,
  X,
} from 'lucide-vue-next'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import '@xterm/xterm/css/xterm.css'

import { apiClient, extractApiError } from '@/api/client'
import AppLoadingState from '@/components/AppLoadingState.vue'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()

interface TerminalTab {
  id: number
  state: 'connecting' | 'connected' | 'closed' | 'error'
  closeReason: string
}

interface TabRuntime {
  term: Terminal | null
  fitAddon: FitAddon | null
  attempt: number
  ws: WebSocket | null
  pingTimer: ReturnType<typeof setInterval> | null
}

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

const tabs = ref<TerminalTab[]>([])
const activeTabId = ref<number | null>(null)
const activeTab = computed(() => tabs.value.find((t) => t.id === activeTabId.value) ?? null)

const viewportRef = ref<HTMLElement | null>(null)
const containerMap = new Map<number, HTMLElement>()
const runtimeMap = new Map<number, TabRuntime>()
let nextTabSeq = 1
let resizeObserver: ResizeObserver | null = null
const encoder = new TextEncoder()

function getRuntime(tabId: number): TabRuntime {
  let rt = runtimeMap.get(tabId)
  if (!rt) {
    rt = { attempt: 0, term: null, fitAddon: null, ws: null, pingTimer: null }
    runtimeMap.set(tabId, rt)
  }
  return rt
}

function setContainerRef(tabId: number, el: HTMLElement | null) {
  if (el) {
    containerMap.set(tabId, el)
  } else {
    containerMap.delete(tabId)
  }
}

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
  const request = ++statusRequest
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/terminal/status')
    if (request !== statusRequest) return
    if (error || !data) {
      toast.error(extractApiError(error, t('term.statusError')))
      return
    }
    Object.assign(status, data)
  } finally {
    // Leave the loading branch before createTab waits for its DOM ref.
    if (request === statusRequest) initialized.value = true
  }

  if (!status.enabled || !status.supported) {
    disposeAllTabs()
  } else if (!tabs.value.length) {
    await createTab()
  }
}

async function createTab() {
  if (!status.enabled || !status.supported) return
  if (tabs.value.length >= status.max_sessions) {
    toast.info(t('term.limit', { max: status.max_sessions }))
    return
  }

  const seq = nextTabSeq++
  const tab: TerminalTab = {
    id: seq,
    state: 'connecting',
    closeReason: '',
  }

  tabs.value.push(tab)
  activeTabId.value = tab.id

  const reactiveTab = tabs.value.find((t) => t.id === tab.id) ?? tab
  await nextTick()
  mountTerminalForTab(reactiveTab)
  await connectTab(reactiveTab)
}

function mountTerminalForTab(tab: TerminalTab) {
  const el = containerMap.get(tab.id)
  if (!el) return

  const rt = getRuntime(tab.id)
  if (rt.term) {
    rt.term.dispose()
    rt.term = null
  }

  const term = new Terminal({
    cursorBlink: true,
    cursorStyle: 'bar',
    fontSize: fontSize.value,
    lineHeight: 1.25,
    fontFamily: "'JetBrains Mono', 'Cascadia Code', 'Fira Code', Consolas, Menlo, monospace",
    scrollback: 5000,
    allowProposedApi: false,
    theme: {
      background: '#090c14',
      foreground: '#e4e9f5',
      cursor: '#38bdf8',
      cursorAccent: '#090c14',
      selectionBackground: 'rgba(56, 189, 248, 0.28)',
      black: '#181c28',
      red: '#f87171',
      green: '#34d399',
      yellow: '#fbbf24',
      blue: '#60a5fa',
      magenta: '#c084fc',
      cyan: '#22d3ee',
      white: '#e4e9f5',
      brightBlack: '#525a70',
      brightRed: '#fca5a5',
      brightGreen: '#6ee7b7',
      brightYellow: '#fde047',
      brightBlue: '#93c5fd',
      brightMagenta: '#d8b4fe',
      brightCyan: '#67e8f9',
      brightWhite: '#ffffff',
    },
  })

  const fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.loadAddon(new WebLinksAddon())

  // Ctrl+Shift+C 复制选中内容（保留 Ctrl+C 发送 SIGINT）
  term.attachCustomKeyEventHandler((ev) => {
    if (ev.type === 'keydown' && ev.ctrlKey && ev.shiftKey && ev.code === 'KeyC') {
      const sel = term.getSelection()
      if (sel) {
        void copyToClipboard(sel).then((ok) => {
          if (ok) toast.success(t('term.copied'))
        })
      }
      return false
    }
    return true
  })

  term.open(el)
  fitAddon.fit()
  term.focus()

  term.onData((data) => {
    const cur = runtimeMap.get(tab.id)
    if (cur?.ws && cur.ws.readyState === WebSocket.OPEN) {
      cur.ws.send(encoder.encode(data))
    }
  })

  // Reply to OSC 10 (foreground) / OSC 11 (background) color queries so modern TUIs
  // (e.g. Codex CLI, Claude Code, Neovim) detect the dark theme immediately without timing out.
  term.parser.registerOscHandler(10, (data) => {
    if (data === '?') {
      const cur = runtimeMap.get(tab.id)
      if (cur?.ws && cur.ws.readyState === WebSocket.OPEN) {
        cur.ws.send(encoder.encode('\x1b]10;rgb:e4e4/e9e9/f5f5\x1b\\'))
      }
      return true
    }
    return false
  })
  term.parser.registerOscHandler(11, (data) => {
    if (data === '?') {
      const cur = runtimeMap.get(tab.id)
      if (cur?.ws && cur.ws.readyState === WebSocket.OPEN) {
        cur.ws.send(encoder.encode('\x1b]11;rgb:0909/0c0c/1414\x1b\\'))
      }
      return true
    }
    return false
  })

  term.onResize(({ cols, rows }) => {
    sendResize(tab.id, cols, rows)
  })

  rt.term = term
  rt.fitAddon = fitAddon
}

async function connectTab(tab: TerminalTab) {
  const rt = runtimeMap.get(tab.id)
  if (!rt?.term) return
  const attempt = ++rt.attempt
  cleanupSocket(tab.id)
  tab.state = 'connecting'
  tab.closeReason = ''

  const { data, error } = await apiClient.POST('/api/v1/terminal/tickets')
  // The tab may have closed or started a newer reconnect while awaiting the ticket.
  if (runtimeMap.get(tab.id) !== rt || attempt !== rt.attempt) return
  if (error || !data?.ticket) {
    const msg = extractApiError(error, t('term.ticketError'))
    tab.state = 'error'
    tab.closeReason = msg
    rt.term?.writeln(`\r\n\x1b[31m[MingYue] ${msg}\x1b[0m`)
    return
  }

  const { cols, rows } = rt.term
  const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${wsProto}//${window.location.host}/api/v1/terminal/ws?ticket=${encodeURIComponent(data.ticket)}&cols=${cols}&rows=${rows}`

  const ws = new WebSocket(wsUrl)
  ws.binaryType = 'arraybuffer'
  rt.ws = ws

  ws.onopen = () => {
    tab.state = 'connected'
    rt.fitAddon?.fit()
    if (rt.term && activeTabId.value === tab.id) {
      sendResize(tab.id, rt.term.cols, rt.term.rows)
      rt.term.focus()
    }
    rt.pingTimer = setInterval(() => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'ping' }))
      }
    }, 25000)
  }

  ws.onmessage = (ev) => {
    if (ev.data instanceof ArrayBuffer) {
      rt.term?.write(new Uint8Array(ev.data))
      return
    }
    if (typeof ev.data === 'string') {
      try {
        const msg = JSON.parse(ev.data) as { type?: string; reason?: string }
        if (msg.type === 'exit') {
          tab.closeReason = msg.reason || t('term.ended')
          rt.term?.writeln(`\r\n\x1b[33m[MingYue] ${tab.closeReason}\x1b[0m`)
        }
      } catch {
        // Ignore non-JSON control text.
      }
    }
  }

  ws.onerror = () => {
    if (tab.state !== 'closed') {
      tab.state = 'error'
      tab.closeReason = t('term.socketError')
    }
  }

  ws.onclose = () => {
    cleanupPing(tab.id)
    if (tab.state !== 'error') {
      tab.state = 'closed'
    }
    if (!tab.closeReason) {
      tab.closeReason = t('term.closed')
    }
  }
}

function sendResize(tabId: number, cols: number, rows: number) {
  const rt = runtimeMap.get(tabId)
  if (rt?.ws && rt.ws.readyState === WebSocket.OPEN && cols > 0 && rows > 0) {
    rt.ws.send(JSON.stringify({ type: 'resize', cols, rows }))
  }
}

function cleanupPing(tabId: number) {
  const rt = runtimeMap.get(tabId)
  if (rt && rt.pingTimer !== null) {
    clearInterval(rt.pingTimer)
    rt.pingTimer = null
  }
}

function cleanupSocket(tabId: number) {
  cleanupPing(tabId)
  const rt = runtimeMap.get(tabId)
  if (rt?.ws) {
    try {
      rt.ws.onopen = null
      rt.ws.onclose = null
      rt.ws.onerror = null
      rt.ws.onmessage = null
      rt.ws.close()
    } catch {
      // Ignore close errors.
    }
    rt.ws = null
  }
}

function disposeTab(tabId: number) {
  cleanupSocket(tabId)
  const rt = runtimeMap.get(tabId)
  if (rt?.term) {
    rt.term.dispose()
    rt.term = null
  }
  runtimeMap.delete(tabId)
}

function disposeAllTabs() {
  for (const t of tabs.value) {
    disposeTab(t.id)
  }
  tabs.value = []
  activeTabId.value = null
}

function fitAndFocus(tabId: number | null) {
  if (tabId === null) return
  const rt = runtimeMap.get(tabId)
  rt?.fitAddon?.fit()
  rt?.term?.focus()
}

function selectTab(id: number) {
  activeTabId.value = id
  nextTick(() => {
    fitAndFocus(id)
  })
}

function closeTab(id: number) {
  const idx = tabs.value.findIndex((t) => t.id === id)
  if (idx < 0) return
  tabs.value.splice(idx, 1)
  disposeTab(id)

  if (activeTabId.value === id) {
    const next = tabs.value[Math.max(0, idx - 1)]
    activeTabId.value = next ? next.id : null
    if (next) {
      nextTick(() => {
        fitAndFocus(next.id)
      })
    }
  }
}

function clearActiveTab() {
  if (activeTabId.value === null) return
  const rt = runtimeMap.get(activeTabId.value)
  rt?.term?.clear()
  rt?.term?.focus()
}

async function reconnectActiveTab() {
  if (!activeTab.value) {
    await createTab()
    return
  }
  const rt = runtimeMap.get(activeTab.value.id)
  rt?.term?.writeln(`\r\n\x1b[36m[MingYue] ${t('term.reconnecting')}\x1b[0m`)
  await connectTab(activeTab.value)
}

function adjustFontSize(delta: number) {
  const next = Math.min(22, Math.max(11, fontSize.value + delta))
  if (next === fontSize.value) return
  fontSize.value = next
  for (const rt of runtimeMap.values()) {
    if (rt.term) {
      rt.term.options.fontSize = next
      rt.fitAddon?.fit()
    }
  }
}

function toggleExpanded() {
  expanded.value = !expanded.value
  nextTick(() => {
    fitAndFocus(activeTabId.value)
  })
}

function handleResize() {
  if (activeTabId.value !== null) {
    runtimeMap.get(activeTabId.value)?.fitAddon?.fit()
  }
}

// SSE 实时感知 sudo mingyue feature enable / disable terminal
watch(
  () => telemetry.featuresTick,
  () => {
    void loadStatus()
  },
)

watch(viewportRef, (el) => {
  resizeObserver?.disconnect()
  if (el && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      if (activeTabId.value !== null) {
        runtimeMap.get(activeTabId.value)?.fitAddon?.fit()
      }
    })
    resizeObserver.observe(el)
  }
})

onMounted(() => {
  window.addEventListener('resize', handleResize)
  void loadStatus()
})

onUnmounted(() => {
  statusRequest++
  window.removeEventListener('resize', handleResize)
  resizeObserver?.disconnect()
  disposeAllTabs()
})
</script>
