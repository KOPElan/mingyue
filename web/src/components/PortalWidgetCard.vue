<template>
  <!-- 2格：CPU 与系统负载 -->
  <div v-if="type === 'cpu_load'" class="space-y-3.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-sky-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-zinc-400">{{ t('home.cpuLoad') }}</span>
      <Cpu class="w-4 h-4 text-sky-400" />
    </div>
    <div class="flex items-baseline justify-between">
      <div class="text-3xl font-semibold text-white">
        {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-base text-sky-300 ml-0.5">%</span>
      </div>
      <span class="text-xs text-zinc-400">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</span>
    </div>
    <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
      <div
        class="h-full rounded-full bg-gradient-to-r from-sky-400 to-cyan-300 transition-all duration-500"
        :style="{ width: `${Math.min(100, snap?.cpu_percent ?? 0)}%` }"
      />
    </div>
    <div class="flex items-center justify-between text-[11px] text-zinc-400">
      <span>{{ t('home.arch', { os: snap?.os ?? 'linux', arch: snap?.arch ?? 'amd64' }) }}</span>
      <span v-if="snap && (snap.load1 > 0 || snap.os === 'linux')">
        Load: {{ snap.load1 }} / {{ snap.load5 }} / {{ snap.load15 }}
      </span>
    </div>
  </div>

  <!-- 2格：内存与主存储池 -->
  <div v-else-if="type === 'mem_storage'" class="space-y-3 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-violet-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-zinc-400">{{ t('home.memStorage') }}</span>
      <HardDrive class="w-4 h-4 text-violet-400" />
    </div>
    <div class="space-y-1.5">
      <div class="flex items-center justify-between text-xs">
        <span class="text-zinc-300">{{ t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) }) }}</span>
        <span class="text-zinc-400">{{ formatBytes(snap?.mem_used) }} / {{ formatBytes(snap?.mem_total) }}</span>
      </div>
      <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
        <div
          class="h-full rounded-full bg-gradient-to-r from-violet-400 to-fuchsia-400 transition-all duration-500"
          :style="{ width: `${Math.min(100, snap?.mem_percent ?? 0)}%` }"
        />
      </div>
    </div>
    <div class="space-y-1.5 pt-1">
      <div class="flex items-center justify-between text-xs">
        <span class="text-zinc-300">
          {{ t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) }) }}
        </span>
        <span class="text-zinc-400">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</span>
      </div>
      <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
        <div
          class="h-full rounded-full bg-gradient-to-r from-emerald-400 to-teal-300 transition-all duration-500"
          :style="{ width: `${Math.min(100, snap?.disk_percent ?? 0)}%` }"
        />
      </div>
    </div>
  </div>

  <!-- 2格：实时上下行网络吞吐 -->
  <div v-else-if="type === 'network_io'" class="flex flex-col justify-between h-full space-y-2.5 relative">
    <div class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-emerald-500/10 blur-2xl pointer-events-none" />
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-zinc-400">{{ t('home.network') }}</span>
      <Activity class="w-4 h-4 text-emerald-400" />
    </div>
    <div class="grid grid-cols-2 gap-3 py-1">
      <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
        <div class="flex items-center gap-1 text-[11px] text-emerald-400">
          <ArrowDown class="w-3.5 h-3.5" />
          <span>{{ t('home.rxSpeed') }}</span>
        </div>
        <div class="mt-1 text-xl font-semibold text-white">
          {{ rxSpeed.value }}
          <span class="text-xs font-normal text-zinc-400">{{ rxSpeed.unit }}</span>
        </div>
      </div>
      <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
        <div class="flex items-center gap-1 text-[11px] text-sky-400">
          <ArrowUp class="w-3.5 h-3.5" />
          <span>{{ t('home.txSpeed') }}</span>
        </div>
        <div class="mt-1 text-xl font-semibold text-white">
          {{ txSpeed.value }}
          <span class="text-xs font-normal text-zinc-400">{{ txSpeed.unit }}</span>
        </div>
      </div>
    </div>
    <div class="flex items-center justify-between text-[11px] text-zinc-400">
      <span>{{ t('home.rxTotal', { bytes: formatBytes(snap?.net_rx_total) }) }}</span>
      <span>{{ t('home.txTotal', { bytes: formatBytes(snap?.net_tx_total) }) }}</span>
    </div>
  </div>

  <!-- 1格：CPU 紧凑卡 -->
  <div v-else-if="type === 'cpu_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.cpu_mini.title') }}</span>
      <Cpu class="w-3.5 h-3.5 text-sky-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-white">
      {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-xs text-sky-300 ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
        <div class="h-full rounded-full bg-sky-400" :style="{ width: `${Math.min(100, snap?.cpu_percent ?? 0)}%` }" />
      </div>
      <div class="text-[10px] text-zinc-400 truncate">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</div>
    </div>
  </div>

  <!-- 1格：内存紧凑卡 -->
  <div v-else-if="type === 'mem_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.mem_mini.title') }}</span>
      <MemoryStick class="w-3.5 h-3.5 text-violet-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-white">
      {{ (snap?.mem_percent ?? 0).toFixed(0) }}<span class="text-xs text-violet-300 ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
        <div class="h-full rounded-full bg-violet-400" :style="{ width: `${Math.min(100, snap?.mem_percent ?? 0)}%` }" />
      </div>
      <div class="text-[10px] text-zinc-400 truncate">{{ formatBytes(snap?.mem_used) }}</div>
    </div>
  </div>

  <!-- 1格：磁盘紧凑卡 -->
  <div v-else-if="type === 'disk_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.disk_mini.title') }}</span>
      <HardDrive class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-white">
      {{ (snap?.disk_percent ?? 0).toFixed(0) }}<span class="text-xs text-emerald-300 ml-0.5">%</span>
    </div>
    <div class="space-y-1">
      <div class="h-1 w-full rounded-full bg-white/8 overflow-hidden">
        <div class="h-full rounded-full bg-emerald-400" :style="{ width: `${Math.min(100, snap?.disk_percent ?? 0)}%` }" />
      </div>
      <div class="text-[10px] text-zinc-400 truncate">{{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}</div>
    </div>
  </div>

  <!-- 1格：实时网速紧凑卡 -->
  <div v-else-if="type === 'net_mini'" class="flex flex-col justify-between h-full space-y-2">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.net_mini.title') }}</span>
      <Activity class="w-3.5 h-3.5 text-emerald-400 shrink-0" />
    </div>
    <div class="space-y-1 font-mono text-xs">
      <div class="flex items-center justify-between text-emerald-300">
        <span>↓</span>
        <span class="font-semibold text-white">{{ rxSpeed.value }} <span class="text-[10px] text-zinc-400">{{ rxSpeed.unit }}</span></span>
      </div>
      <div class="flex items-center justify-between text-sky-300">
        <span>↑</span>
        <span class="font-semibold text-white">{{ txSpeed.value }} <span class="text-[10px] text-zinc-400">{{ txSpeed.unit }}</span></span>
      </div>
    </div>
  </div>

  <!-- 1格：运行时间紧凑卡 -->
  <div v-else-if="type === 'uptime_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.uptime_mini.title') }}</span>
      <Clock class="w-3.5 h-3.5 text-amber-400 shrink-0" />
    </div>
    <div class="text-lg font-semibold text-white truncate">
      {{ formatUptime(snap?.uptime_sec) }}
    </div>
    <div class="text-[10px] text-zinc-400 truncate">{{ snap?.hostname || 'Linux Host' }}</div>
  </div>

  <!-- 1格：系统负载紧凑卡 -->
  <div v-else-if="type === 'load_mini'" class="flex flex-col justify-between h-full space-y-2.5">
    <div class="flex items-center justify-between">
      <span class="text-[11px] font-medium text-zinc-400 truncate">{{ t('widget.load_mini.title') }}</span>
      <Gauge class="w-3.5 h-3.5 text-cyan-400 shrink-0" />
    </div>
    <div class="text-2xl font-semibold text-white font-mono">
      {{ (snap?.load1 ?? 0).toFixed(2) }}
    </div>
    <div class="text-[10px] text-zinc-400 font-mono truncate">
      {{ (snap?.load5 ?? 0).toFixed(2) }} · {{ (snap?.load15 ?? 0).toFixed(2) }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Activity, ArrowDown, ArrowUp, Clock, Cpu, Gauge, HardDrive, MemoryStick } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { formatBytes, formatSpeed, formatUptime } from '@/utils/format'

defineProps<{
  type: string
}>()

const { t } = useI18n()
const telemetry = useTelemetryStore()

const snap = computed(() => telemetry.snapshot)
const rxSpeed = computed(() => formatSpeed(snap.value?.net_rx_bytes_per_sec))
const txSpeed = computed(() => formatSpeed(snap.value?.net_tx_bytes_per_sec))
</script>
