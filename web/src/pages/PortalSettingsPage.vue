<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 1. 门户基础信息、语言与打开方式 -->
    <form class="fluent-acrylic rounded-2xl p-5 sm:p-6 space-y-5" @submit.prevent="savePortalConfig">
      <div>
        <h2 class="text-lg font-semibold text-white">{{ t('portalSet.title') }}</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          {{ t('portalSet.subtitle') }}
        </p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('portalSet.portalTitle') }}</label>
          <input v-model="portalForm.title" required class="ui-input ui-input-md" />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('portalSet.greeting') }}</label>
          <input v-model="portalForm.greeting" class="ui-input ui-input-md" />
        </div>
      </div>

      <div>
        <div class="flex items-center justify-between mb-1.5">
          <label class="block text-xs text-zinc-400">{{ t('portalSet.logoIcon') }}</label>
          <button v-if="portalForm.logo_icon" type="button" class="text-[11px] text-sky-400 hover:underline"
            @click="portalForm.logo_icon = ''">
            {{ t('common.resetDefault') }}
          </button>
        </div>
        <IconPicker v-model="portalForm.logo_icon" accent="sky" compact />
      </div>

      <label class="inline-flex items-center gap-2.5 text-sm text-zinc-300 cursor-pointer pt-1">
        <input v-model="portalForm.clock_24h" type="checkbox" class="rounded accent-blue-500 w-4 h-4" />
        <span>{{ t('portalSet.clock24h') }}</span>
      </label>


      <!-- 天气显示与地区配置（Open-Meteo 免费免 Key） -->
      <div class="rounded-xl bg-black/25 border border-white/8 p-4 space-y-3">
        <div class="flex items-center justify-between gap-4">
          <div class="space-y-0.5 min-w-0">
            <div class="text-xs font-medium text-zinc-200">{{ t('weather.settingsTitle') }}</div>
            <p class="text-[11px] text-zinc-400 leading-relaxed">
              {{ t('weather.settingsDesc') }}
            </p>
          </div>
          <label class="relative inline-flex items-center cursor-pointer shrink-0">
            <input v-model="portalForm.weather_enabled" type="checkbox" class="sr-only peer" />
            <div
              class="ui-toggle-track w-11 h-6 rounded-full transition-all after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-5 after:h-5 after:rounded-full after:bg-white after:shadow-sm after:transition-transform peer-checked:after:translate-x-5" />
          </label>
        </div>

        <div class="space-y-2 pt-1">
          <div class="flex items-center gap-2">
            <SearchInput
              v-model="weatherQuery"
              size="sm"
              :placeholder="t('weather.searchPlaceholder')"
              class="flex-1"
              @keydown.enter.prevent="searchWeatherCity"
            />
            <button type="button" :disabled="searchingWeather" class="btn-secondary btn-sm shrink-0"
              @click="searchWeatherCity">
              {{ searchingWeather ? t('common.loading') : t('weather.searchBtn') }}
            </button>
          </div>

          <div v-if="portalForm.weather_city"
            class="text-[11px] text-emerald-300 flex items-center justify-between gap-2 px-1">
            <span>
              {{ t('weather.currentCity', {
                city: portalForm.weather_city, lat: portalForm.weather_lat.toFixed(2), lon:
                  portalForm.weather_lon.toFixed(2) }) }}
            </span>
            <button type="button" class="text-zinc-400 hover:text-white" @click="clearWeatherCity">
              {{ t('common.delete') }}
            </button>
          </div>

          <div v-if="weatherResults.length > 0"
            class="rounded-xl bg-black/35 border border-white/10 divide-y divide-white/6 max-h-48 overflow-y-auto">
            <button v-for="loc in weatherResults" :key="`${loc.latitude}-${loc.longitude}`" type="button"
              class="w-full px-3 py-2 text-left text-xs hover:bg-white/10 flex items-center justify-between gap-2 transition-colors"
              @click="pickWeatherCity(loc)">
              <span class="text-white truncate">
                {{ loc.name }}
                <span v-if="loc.admin1" class="text-zinc-400"> · {{ loc.admin1 }}</span>
                <span v-if="loc.country" class="text-zinc-500"> · {{ loc.country }}</span>
              </span>
              <span class="text-[10px] font-mono text-zinc-500 shrink-0">
                {{ loc.latitude.toFixed(2) }}, {{ loc.longitude.toFixed(2) }}
              </span>
            </button>
          </div>
        </div>
      </div>

      <!-- 界面语言配置 -->
      <div class="space-y-2.5 pt-3 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">{{ t('portalSet.languageTitle') }}</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            {{ t('portalSet.languageDesc') }}
          </p>
        </div>

        <div class="grid grid-cols-3 gap-2.5">
          <button v-for="lang in LOCALE_OPTIONS" :key="lang.id" type="button"
            class="rounded-xl px-3.5 py-2.5 border text-left transition-all flex items-center justify-between gap-2"
            :class="portalForm.locale === lang.id
                ? 'ui-accent-active'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
              " @click="selectLocale(lang.id)">
            <div class="min-w-0">
              <div class="text-xs sm:text-sm font-medium text-white truncate">{{ lang.nativeLabel }}</div>
              <div class="text-[10px] text-zinc-400 font-mono">{{ lang.id }}</div>
            </div>
            <span v-if="portalForm.locale === lang.id" class="w-2 h-2 rounded-full ui-accent-dot shrink-0" />
          </button>
        </div>
      </div>

      <!-- 核心应用打开方式与 Dock 行为配置 -->
      <div class="space-y-3 pt-3 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">{{ t('portalSet.launchTitle') }}</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            {{ t('portalSet.launchDesc') }}
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
          <button type="button" class="text-left rounded-xl p-3.5 border transition-all" :class="portalForm.app_launch_mode === 'modal'
              ? 'ui-accent-active'
              : 'bg-white/4 border-white/10 hover:bg-white/8'
            " @click="portalForm.app_launch_mode = 'modal'">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">{{ t('portalSet.launchModal') }}</span>
              <span v-if="portalForm.app_launch_mode === 'modal'" class="w-2 h-2 rounded-full ui-accent-dot" />
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              {{ t('portalSet.launchModalDesc') }}
            </p>
          </button>

          <button type="button" class="text-left rounded-xl p-3.5 border transition-all" :class="portalForm.app_launch_mode === 'fullscreen'
              ? 'ui-accent-active'
              : 'bg-white/4 border-white/10 hover:bg-white/8'
            " @click="portalForm.app_launch_mode = 'fullscreen'">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">{{ t('portalSet.launchFullscreen') }}</span>
              <span v-if="portalForm.app_launch_mode === 'fullscreen'" class="w-2 h-2 rounded-full ui-accent-dot" />
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              {{ t('portalSet.launchFullscreenDesc') }}
            </p>
          </button>
        </div>

        <!-- 底部 Dock 栏自动隐藏开关 -->
        <div class="rounded-xl bg-black/25 border border-white/8 p-4 flex items-center justify-between gap-4">
          <div class="space-y-0.5 min-w-0">
            <div class="text-xs font-medium text-zinc-200">{{ t('portalSet.dockAutoHide') }}</div>
            <p class="text-[11px] text-zinc-400 leading-relaxed">
              {{ t('portalSet.dockAutoHideDesc') }}
            </p>
          </div>
          <label class="relative inline-flex items-center cursor-pointer shrink-0">
            <input v-model="portalForm.dock_auto_hide" type="checkbox" class="sr-only peer"
              @change="syncLiveWallpaperPreview" />
            <div
              class="ui-toggle-track w-11 h-6 rounded-full transition-all after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-5 after:h-5 after:rounded-full after:bg-white after:shadow-sm after:transition-transform peer-checked:after:translate-x-5" />
          </label>
        </div>
      </div>

      <!-- 2. 外观主题模式与主题色 -->
      <div class="space-y-3.5 pt-3 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">{{ t('portalSet.themeTitle') }}</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            {{ t('portalSet.themeDesc') }}
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <button v-for="opt in themeOptions" :key="opt.value" type="button"
            class="text-left rounded-xl p-3.5 border transition-all space-y-1.5" :class="portalForm.theme_mode === opt.value
                ? 'ui-accent-active'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
              " @click="selectThemeMode(opt.value)">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <component :is="opt.icon" class="w-4 h-4 ui-accent-text" />
                <span class="text-sm font-medium text-white">{{ t(opt.labelKey) }}</span>
              </div>
              <span v-if="portalForm.theme_mode === opt.value" class="w-2 h-2 rounded-full ui-accent-dot" />
            </div>
            <p class="text-[11px] text-zinc-400">{{ t(opt.descKey) }}</p>
          </button>
        </div>

        <!-- 主题强调色选择器 -->
        <div class="rounded-xl bg-black/25 border border-white/8 p-4 space-y-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <div class="text-xs font-medium text-zinc-200">{{ t('portalSet.accentTitle') }}</div>
              <div class="text-[11px] text-zinc-400">{{ t('portalSet.accentDesc') }}</div>
            </div>
            <span class="text-[11px] font-medium ui-accent-text shrink-0">
              {{ activeAccentLabel }}
            </span>
          </div>

          <div class="grid grid-cols-4 sm:grid-cols-8 gap-2">
            <button v-for="pal in ACCENT_PALETTES" :key="pal.id" type="button"
              class="group flex flex-col items-center gap-1.5 rounded-xl py-2 px-1 border transition-all" :class="portalForm.accent_color === pal.id
                  ? 'ui-accent-active'
                  : 'bg-white/4 border-transparent hover:bg-white/8'
                " @click="selectAccentColor(pal.id)">
              <span
                class="keep-light-text w-6 h-6 rounded-full flex items-center justify-center shadow-sm transition-transform group-hover:scale-110"
                :style="{ backgroundColor: pal.swatch }">
                <Check v-if="portalForm.accent_color === pal.id" class="w-3.5 h-3.5 text-white stroke-[2.75]" />
              </span>
              <span class="text-[11px] text-zinc-300 truncate max-w-full">{{ accentLabel(pal.id) }}</span>
            </button>
          </div>
        </div>

        <!-- 毛玻璃材质调节（全局实时生效） -->
        <div class="rounded-xl bg-black/25 border border-white/8 p-4 space-y-3 mt-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <div class="text-xs font-medium text-zinc-200">{{ t('portalSet.glassTitle') }}</div>
                <span
                  class="inline-flex items-center gap-1.5 text-[10px] font-medium px-2 py-0.5 rounded-full border"
                  :class="
                    refractionSupported
                      ? 'bg-emerald-500/12 border-emerald-400/30 text-emerald-300'
                      : 'bg-amber-500/12 border-amber-400/30 text-amber-300'
                  "
                >
                  <span
                    class="w-1.5 h-1.5 rounded-full"
                    :class="refractionSupported ? 'bg-emerald-400' : 'bg-amber-400'"
                  />
                  {{ refractionSupported ? t('portalSet.glassEngineOptical') : t('portalSet.glassEngineFallback') }}
                </span>
              </div>
              <div class="text-[11px] text-zinc-400">{{ t('portalSet.glassDesc') }}</div>
            </div>
            <button type="button" class="btn-ghost btn-sm shrink-0 ui-accent-text" @click="resetGlassDefaults">
              {{ t('common.resetDefault') }}
            </button>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">{{ t('portalSet.glassRefraction') }}</span>
                <span class="font-mono ui-accent-text">{{ portalForm.glass_refraction }}</span>
              </div>
              <input v-model.number="portalForm.glass_refraction" type="range" min="0" max="44" step="1"
                class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">{{ t('portalSet.glassChroma') }}</span>
                <span class="font-mono ui-accent-text">{{ portalForm.glass_chroma }}%</span>
              </div>
              <input v-model.number="portalForm.glass_chroma" type="range" min="0" max="100" step="5"
                class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">{{ t('portalSet.glassBlur') }}</span>
                <span class="font-mono ui-accent-text">{{ portalForm.glass_blur }} px</span>
              </div>
              <input v-model.number="portalForm.glass_blur" type="range" min="0" max="24" step="1"
                class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">{{ t('portalSet.glassOpacity') }}</span>
                <span class="font-mono ui-accent-text">{{ portalForm.glass_opacity }}%</span>
              </div>
              <input v-model.number="portalForm.glass_opacity" type="range" min="0" max="60" step="1"
                class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
            </div>
          </div>

          <p class="text-[11px] text-zinc-500">{{ t('portalSet.glassHint') }}</p>
        </div>
      </div>

      <!-- 3. 背景图像 / 壁纸配置 -->
      <div class="space-y-4 pt-3 border-t border-white/10">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <label class="block text-xs font-medium text-zinc-200">{{ t('portalSet.wallpaperTitle') }}</label>
            <p class="text-[11px] text-zinc-400 mt-0.5">
              {{ t('portalSet.wallpaperDesc') }}
            </p>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" :disabled="uploadingWallpaper" class="btn-soft" @click="wallpaperInputRef?.click()">
              <Upload class="w-3.5 h-3.5" />
              <span>{{ uploadingWallpaper ? t('common.uploading') : t('portalSet.uploadWallpaper') }}</span>
            </button>
            <input ref="wallpaperInputRef" type="file" accept="image/jpeg,image/png,image/webp,image/gif,image/avif"
              class="hidden" @change="handleWallpaperFileChange" />
            <button v-if="portalForm.wallpaper_url" type="button" class="btn-danger" @click="handleClearWallpaper">
              <Trash2 class="w-3.5 h-3.5" />
              <span>{{ t('common.resetDefault') }}</span>
            </button>
          </div>
        </div>

        <!-- 内置精选氛围预设 -->
        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
          <button v-for="preset in WALLPAPER_PRESETS" :key="preset.id || 'default'" type="button"
            class="group relative h-16 rounded-xl overflow-hidden border transition-all text-left" :class="portalForm.wallpaper_url === preset.id
                ? 'ui-accent-active scale-[1.02]'
                : 'border-white/12 hover:border-white/30'
              " @click="selectPreset(preset.id)">
            <div class="absolute inset-0"
              :style="{ background: portal.resolvedTheme === 'light' ? preset.lightBg : preset.darkBg }" />
            <span
              class="keep-light-text absolute inset-x-0 bottom-0 px-2 py-1 text-[11px] font-medium text-white bg-gradient-to-t from-black/65 to-transparent">
              {{ presetLabel(preset.id) }}
            </span>
          </button>
        </div>

        <!-- 在线图片 URL 输入 -->
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('portalSet.wallpaperUrlLabel') }}</label>
          <div class="flex gap-2">
            <input v-model="portalForm.wallpaper_url" :placeholder="t('portalSet.wallpaperUrlPlaceholder')"
              class="ui-input flex-1 font-mono" @input="syncLiveWallpaperPreview" />
          </div>
        </div>

        <!-- 壁纸实时调节滑块（仅当使用图片壁纸时展示） -->
        <div v-if="hasCustomImage"
          class="rounded-xl bg-black/25 border border-white/8 p-4 grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div class="space-y-1.5">
            <div class="flex items-center justify-between text-xs">
              <span class="text-zinc-300">{{ t('portalSet.wallpaperBlur') }}</span>
              <span class="font-mono ui-accent-text">{{ portalForm.wallpaper_blur }} px</span>
            </div>
            <input v-model.number="portalForm.wallpaper_blur" type="range" min="0" max="24" step="1"
              class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
          </div>

          <div class="space-y-1.5">
            <div class="flex items-center justify-between text-xs">
              <span class="text-zinc-300">{{ t('portalSet.wallpaperDim') }}</span>
              <span class="font-mono ui-accent-text">{{ portalForm.wallpaper_dim }}%</span>
            </div>
            <input v-model.number="portalForm.wallpaper_dim" type="range" min="0" max="80" step="5"
              class="w-full cursor-pointer" @input="syncLiveWallpaperPreview" />
          </div>
        </div>
      </div>

      <div class="pt-2">
        <button type="submit" :disabled="savingPortal" class="btn-primary btn-lg">
          {{ savingPortal ? t('common.saving') : t('portalSet.saveBtn') }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { Check, Monitor, Moon, Sun, Trash2, Upload } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import IconPicker from '@/components/IconPicker.vue'
import SearchInput from '@/components/SearchInput.vue'
import { LOCALE_OPTIONS, normalizeLocale, useI18n, type Locale, type MessageKey } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { isChromiumRefractionSupported } from '@/utils/liquidGlass'
import {
  ACCENT_PALETTES,
  DEFAULT_LIQUID_GLASS,
  isImageWallpaper,
  normalizeAccentColor,
  WALLPAPER_PRESETS,
  type AccentColor,
  type ThemeMode,
} from '@/utils/theme'

const { t } = useI18n()
const portal = usePortalStore()
const toast = useToastStore()
const refractionSupported = isChromiumRefractionSupported()

const savingPortal = ref(false)
const uploadingWallpaper = ref(false)
const wallpaperInputRef = ref<HTMLInputElement | null>(null)

const themeOptions: { value: ThemeMode; labelKey: MessageKey; descKey: MessageKey; icon: typeof Moon }[] = [
  { value: 'dark', labelKey: 'portalSet.themeDark', descKey: 'portalSet.themeDarkDesc', icon: Moon },
  { value: 'light', labelKey: 'portalSet.themeLight', descKey: 'portalSet.themeLightDesc', icon: Sun },
  { value: 'system', labelKey: 'portalSet.themeSystem', descKey: 'portalSet.themeSystemDesc', icon: Monitor },
]

const portalForm = reactive({
  title: portal.settings.title,
  logo_icon: portal.settings.logo_icon || '',
  greeting: portal.settings.greeting,
  clock_24h: portal.settings.clock_24h,
  app_launch_mode: portal.settings.app_launch_mode || 'modal',
  dock_auto_hide: Boolean(portal.settings.dock_auto_hide),
  theme_mode: (portal.settings.theme_mode || 'dark') as ThemeMode,
  accent_color: normalizeAccentColor(portal.settings.accent_color),
  locale: normalizeLocale(portal.settings.locale),
  wallpaper_url: portal.settings.wallpaper_url || '',
  wallpaper_blur: portal.settings.wallpaper_blur ?? 0,
  wallpaper_dim: portal.settings.wallpaper_dim ?? 35,
  glass_blur: portal.settings.glass_blur ?? DEFAULT_LIQUID_GLASS.blur,
  glass_opacity: portal.settings.glass_opacity ?? DEFAULT_LIQUID_GLASS.opacity,
  glass_refraction: portal.settings.glass_refraction ?? DEFAULT_LIQUID_GLASS.refraction,
  glass_chroma: portal.settings.glass_chroma ?? DEFAULT_LIQUID_GLASS.chroma,
  weather_enabled: Boolean(portal.settings.weather_enabled),
  weather_city: portal.settings.weather_city || '',
  weather_lat: portal.settings.weather_lat ?? 0,
  weather_lon: portal.settings.weather_lon ?? 0,
})

const weatherQuery = ref(portal.settings.weather_city || '')
const searchingWeather = ref(false)
const weatherResults = ref<{ name: string; admin1?: string; country?: string; latitude: number; longitude: number }[]>([])

async function searchWeatherCity() {
  const q = weatherQuery.value.trim()
  if (!q) return
  searchingWeather.value = true
  try {
    const lang = portalForm.locale.startsWith('en') ? 'en' : 'zh'
    const { data } = await apiClient.GET('/api/v1/weather/search', {
      params: { query: { q, lang } },
    })
    weatherResults.value = data?.results ?? []
    if (weatherResults.value.length === 0) {
      toast.info(t('weather.noResult'))
    }
  } finally {
    searchingWeather.value = false
  }
}

function pickWeatherCity(loc: { name: string; admin1?: string; country?: string; latitude: number; longitude: number }) {
  portalForm.weather_city = loc.name
  portalForm.weather_lat = loc.latitude
  portalForm.weather_lon = loc.longitude
  weatherQuery.value = loc.name
  weatherResults.value = []
}

function clearWeatherCity() {
  portalForm.weather_city = ''
  portalForm.weather_lat = 0
  portalForm.weather_lon = 0
  weatherQuery.value = ''
  weatherResults.value = []
}

const hasCustomImage = computed(() => isImageWallpaper(portalForm.wallpaper_url))
const activeAccentLabel = computed(() => accentLabel(portalForm.accent_color))

function accentLabel(id: AccentColor): string {
  return t(`accent.${id}` as MessageKey)
}

function presetLabel(id: string): string {
  const keyMap: Record<string, MessageKey> = {
    '': 'preset.default',
    'preset:aurora': 'preset.aurora',
    'preset:ocean': 'preset.ocean',
    'preset:sunset': 'preset.sunset',
    'preset:forest': 'preset.forest',
  }
  return t(keyMap[id] ?? 'preset.default')
}

watch(
  () => portal.settings,
  (s) => {
    portalForm.title = s.title
    portalForm.logo_icon = s.logo_icon || ''
    portalForm.greeting = s.greeting
    portalForm.clock_24h = s.clock_24h
    portalForm.app_launch_mode = s.app_launch_mode === 'fullscreen' ? 'fullscreen' : 'modal'
    portalForm.dock_auto_hide = Boolean(s.dock_auto_hide)
    portalForm.theme_mode = (s.theme_mode === 'light' || s.theme_mode === 'system' ? s.theme_mode : 'dark') as ThemeMode
    portalForm.accent_color = normalizeAccentColor(s.accent_color)
    portalForm.locale = normalizeLocale(s.locale)
    portalForm.wallpaper_url = s.wallpaper_url || ''
    portalForm.wallpaper_blur = s.wallpaper_blur ?? 0
    portalForm.wallpaper_dim = s.wallpaper_dim ?? 35
    portalForm.glass_blur = s.glass_blur ?? DEFAULT_LIQUID_GLASS.blur
    portalForm.glass_opacity = s.glass_opacity ?? DEFAULT_LIQUID_GLASS.opacity
    portalForm.glass_refraction = s.glass_refraction ?? DEFAULT_LIQUID_GLASS.refraction
    portalForm.glass_chroma = s.glass_chroma ?? DEFAULT_LIQUID_GLASS.chroma
    portalForm.weather_enabled = Boolean(s.weather_enabled)
    portalForm.weather_city = s.weather_city || ''
    portalForm.weather_lat = s.weather_lat ?? 0
    portalForm.weather_lon = s.weather_lon ?? 0
    if (!weatherQuery.value && s.weather_city) {
      weatherQuery.value = s.weather_city
    }
  },
  { immediate: true },
)

function syncLiveWallpaperPreview() {
  portal.settings = {
    ...portal.settings,
    dock_auto_hide: portalForm.dock_auto_hide,
    theme_mode: portalForm.theme_mode,
    accent_color: portalForm.accent_color,
    locale: portalForm.locale,
    wallpaper_url: portalForm.wallpaper_url,
    wallpaper_blur: portalForm.wallpaper_blur,
    wallpaper_dim: portalForm.wallpaper_dim,
    glass_blur: portalForm.glass_blur,
    glass_opacity: portalForm.glass_opacity,
    glass_refraction: portalForm.glass_refraction,
    glass_chroma: portalForm.glass_chroma,
  }
}

function resetGlassDefaults() {
  portalForm.glass_blur = DEFAULT_LIQUID_GLASS.blur
  portalForm.glass_opacity = DEFAULT_LIQUID_GLASS.opacity
  portalForm.glass_refraction = DEFAULT_LIQUID_GLASS.refraction
  portalForm.glass_chroma = DEFAULT_LIQUID_GLASS.chroma
  syncLiveWallpaperPreview()
}

function selectThemeMode(mode: ThemeMode) {
  portalForm.theme_mode = mode
  syncLiveWallpaperPreview()
}

function selectAccentColor(color: AccentColor) {
  portalForm.accent_color = color
  syncLiveWallpaperPreview()
}

function selectLocale(next: Locale) {
  portalForm.locale = next
  syncLiveWallpaperPreview()
}

function selectPreset(presetId: string) {
  portalForm.wallpaper_url = presetId
  syncLiveWallpaperPreview()
}

async function handleWallpaperFileChange(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  uploadingWallpaper.value = true
  try {
    const updated = await portal.uploadWallpaper(file)
    portalForm.wallpaper_url = updated.wallpaper_url
    toast.success(t('portalSet.wallpaperUploaded'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.upload'))
  } finally {
    uploadingWallpaper.value = false
  }
}

async function handleClearWallpaper() {
  try {
    await portal.clearWallpaper()
    portalForm.wallpaper_url = ''
    toast.success(t('portalSet.wallpaperCleared'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.resetDefault'))
  }
}

async function savePortalConfig() {
  savingPortal.value = true
  try {
    await portal.saveSettings({ ...portalForm, widgets: portal.settings.widgets })
    toast.success(t('portalSet.saved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  } finally {
    savingPortal.value = false
  }
}
</script>
