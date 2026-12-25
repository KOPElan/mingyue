<template>
  <template v-if="bare">
    <img
      v-if="showLibraryImg"
      :src="librarySrc"
      :alt="icon"
      class="w-5 h-5 object-contain shrink-0 select-none pointer-events-none"
      loading="lazy"
      decoding="async"
      @error="imgFailed = true"
    />
    <component
      v-else
      :is="resolvedIcon"
      :class="['w-[18px] h-[18px] shrink-0', bareAccentClass]"
    />
  </template>
  <div
    v-else
    :class="[
      'app-icon-tile flex items-center justify-center rounded-[22.5%] ring-1 ring-white/15 transition-transform duration-200 overflow-hidden',
      sizeClass,
      showLibraryImg ? ['app-icon-tile-lib', libAccentClass] : ['shadow-lg', accentGradient],
    ]"
  >
    <img
      v-if="showLibraryImg"
      :src="librarySrc"
      :alt="icon"
      :class="imgSizeClass"
      class="object-contain drop-shadow-sm select-none pointer-events-none"
      loading="lazy"
      decoding="async"
      @error="imgFailed = true"
    />
    <component
      v-else
      :is="resolvedIcon"
      :class="iconSizeClass"
      class="text-white drop-shadow-sm"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, type Component } from 'vue'
import {
  Activity,
  Bot,
  Box,
  Clock,
  Cloud,
  Code2,
  Cpu,
  Database,
  Film,
  FolderOpen,
  Globe,
  HardDrive,
  LayoutGrid,
  Music,
  Send,
  Server,
  Settings,
  Share2,
  ShieldCheck,
  ShoppingBag,
  Terminal,
  Tv,
} from 'lucide-vue-next'
import { isLibraryIcon, libraryIconURL } from '@/utils/icons'

const props = withDefaults(
  defineProps<{
    icon?: string
    accent?: string
    size?: 'sm' | 'dock' | 'md' | 'lg' | 'home' | 'xl'
    bare?: boolean
  }>(),
  {
    icon: 'globe',
    accent: 'sky',
    size: 'md',
    bare: false,
  },
)

const imgFailed = ref(false)

watch(
  () => props.icon,
  () => {
    imgFailed.value = false
  },
)

const showLibraryImg = computed(() => isLibraryIcon(props.icon) && !imgFailed.value)
const librarySrc = computed(() => (isLibraryIcon(props.icon) ? libraryIconURL(props.icon) : ''))

const iconMap: Record<string, Component> = {
  activity: Activity,
  bot: Bot,
  clock: Clock,
  'shield-check': ShieldCheck,
  'shopping-bag': ShoppingBag,
  'folder-open': FolderOpen,
  send: Send,
  box: Box,
  'hard-drive': HardDrive,
  'layout-grid': LayoutGrid,
  'share-2': Share2,
  settings: Settings,
  globe: Globe,
  tv: Tv,
  server: Server,
  terminal: Terminal,
  cpu: Cpu,
  database: Database,
  cloud: Cloud,
  film: Film,
  music: Music,
  code: Code2,
}

const gradientMap: Record<string, string> = {
  sky: 'bg-gradient-to-br from-sky-400 to-blue-600 shadow-sky-500/25',
  indigo: 'bg-gradient-to-br from-indigo-400 to-blue-600 shadow-indigo-500/25',
  cyan: 'bg-gradient-to-br from-cyan-400 to-teal-600 shadow-cyan-500/25',
  teal: 'bg-gradient-to-br from-teal-400 to-emerald-600 shadow-teal-500/25',
  violet: 'bg-gradient-to-br from-violet-400 to-purple-600 shadow-violet-500/25',
  emerald: 'bg-gradient-to-br from-emerald-400 to-teal-600 shadow-emerald-500/25',
  amber: 'bg-gradient-to-br from-amber-400 to-orange-600 shadow-amber-500/25',
  rose: 'bg-gradient-to-br from-rose-400 to-pink-600 shadow-rose-500/25',
  obsidian: 'bg-gradient-to-br from-zinc-700 to-slate-900 shadow-black/45',
  slate: 'bg-gradient-to-br from-slate-500 to-zinc-700 shadow-black/30',
}

const libAccentMap: Record<string, string> = {
  white: 'app-icon-lib-white',
  silver: 'app-icon-lib-silver',
  glass: '',
  'mist-blue': 'app-icon-lib-blue',
  sky: 'app-icon-lib-blue',
  navy: 'app-icon-lib-navy',
  indigo: 'app-icon-lib-navy',
  'mist-cyan': 'app-icon-lib-cyan',
  cyan: 'app-icon-lib-cyan',
  'mist-violet': 'app-icon-lib-violet',
  violet: 'app-icon-lib-violet',
  'mist-emerald': 'app-icon-lib-emerald',
  emerald: 'app-icon-lib-emerald',
  teal: 'app-icon-lib-emerald',
  'mist-amber': 'app-icon-lib-amber',
  amber: 'app-icon-lib-amber',
  'mist-rose': 'app-icon-lib-rose',
  rose: 'app-icon-lib-rose',
  slate: 'app-icon-lib-slate',
  obsidian: 'app-icon-lib-obsidian',
}

const bareAccentMap: Record<string, string> = {
  sky: 'app-bare-sky',
  indigo: 'app-bare-indigo',
  cyan: 'app-bare-cyan',
  teal: 'app-bare-teal',
  violet: 'app-bare-violet',
  emerald: 'app-bare-emerald',
  amber: 'app-bare-amber',
  rose: 'app-bare-rose',
  obsidian: 'app-bare-obsidian',
  slate: 'app-bare-slate',
}

const resolvedIcon = computed(() => iconMap[props.icon] ?? Globe)
const accentGradient = computed(() => gradientMap[props.accent] ?? gradientMap.sky)
const bareAccentClass = computed(() => bareAccentMap[props.accent] ?? 'app-bare-sky')
const libAccentClass = computed(() => libAccentMap[props.accent] ?? '')

const sizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'w-9 h-9 rounded-[22.5%]'
    case 'dock':
      return 'w-10 h-10 sm:w-11 sm:h-11 rounded-[22.5%] dock-icon-gloss'
    case 'lg':
      return 'w-14 h-14 rounded-[22.5%]'
    case 'home':
      return 'w-14 h-14 sm:w-[62px] sm:h-[62px] rounded-[22.5%]'
    case 'xl':
      return 'w-16 h-16 sm:w-[70px] sm:h-[70px] rounded-[22.5%]'
    default:
      return 'w-12 h-12 rounded-[22.5%]'
  }
})

const iconSizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'w-4 h-4'
    case 'dock':
      return 'w-5 h-5'
    case 'lg':
      return 'w-7 h-7'
    case 'home':
      return 'w-7 h-7 sm:w-[30px] sm:h-[30px]'
    case 'xl':
      return 'w-7 h-7 sm:w-8 sm:h-8'
    default:
      return 'w-6 h-6'
  }
})

const imgSizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'w-6 h-6'
    case 'dock':
      return 'w-7 h-7'
    case 'lg':
      return 'w-9 h-9'
    case 'home':
      return 'w-9 h-9 sm:w-10 sm:h-10'
    case 'xl':
      return 'w-10 h-10 sm:w-11 sm:h-11'
    default:
      return 'w-7 h-7'
  }
})
</script>
