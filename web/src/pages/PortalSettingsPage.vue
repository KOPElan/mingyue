<template>
  <div class="space-y-6 max-w-3xl">
    <!-- 1. 门户基础信息与打开方式 -->
    <form class="fluent-acrylic rounded-2xl p-6 space-y-5" @submit.prevent="savePortalConfig">
      <div>
        <h2 class="text-lg font-semibold text-white">门户设置</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          自定义门户桌面品牌标题、欢迎问候语、时钟制式、核心应用打开方式以及外观主题与背景壁纸
        </p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">门户桌面标题</label>
          <input
            v-model="portalForm.title"
            required
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">顶部问候语</label>
          <input
            v-model="portalForm.greeting"
            class="w-full rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-sm text-white focus:outline-none focus:border-sky-400"
          />
        </div>
      </div>

      <label class="inline-flex items-center gap-2.5 text-sm text-zinc-300 cursor-pointer pt-1">
        <input
          v-model="portalForm.clock_24h"
          type="checkbox"
          class="rounded accent-sky-400 w-4 h-4"
        />
        <span>使用 24 小时制数字时钟</span>
      </label>

      <!-- 核心应用打开方式配置 -->
      <div class="space-y-2 pt-3 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">核心应用默认打开方式</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            控制点击文件管理器、Anydrop、Docker、磁盘、共享、终端等内置应用时的呈现方式
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
          <button
            type="button"
            class="text-left rounded-xl p-3.5 border transition-all"
            :class="
              portalForm.app_launch_mode === 'modal'
                ? 'bg-sky-500/15 border-sky-400/60 ring-1 ring-sky-400/30'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
            "
            @click="portalForm.app_launch_mode = 'modal'"
          >
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">窗口模式 (Modal)</span>
              <span
                v-if="portalForm.app_launch_mode === 'modal'"
                class="text-[10px] px-2 py-0.5 rounded-full bg-sky-400/20 text-sky-300"
              >
                当前选择
              </span>
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              在当前页面上方以毛玻璃窗口弹出，随时可通过底部 Dock 切换应用或一键切全屏页。
            </p>
          </button>

          <button
            type="button"
            class="text-left rounded-xl p-3.5 border transition-all"
            :class="
              portalForm.app_launch_mode === 'fullscreen'
                ? 'bg-sky-500/15 border-sky-400/60 ring-1 ring-sky-400/30'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
            "
            @click="portalForm.app_launch_mode = 'fullscreen'"
          >
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-white">全屏页面模式</span>
              <span
                v-if="portalForm.app_launch_mode === 'fullscreen'"
                class="text-[10px] px-2 py-0.5 rounded-full bg-sky-400/20 text-sky-300"
              >
                当前选择
              </span>
            </div>
            <p class="text-xs text-zinc-400 mt-1 leading-relaxed">
              点击后直接路由跳转至独立全宽页面（/apps/*），最大化内容操作视野。
            </p>
          </button>
        </div>
      </div>

      <!-- 2. 外观主题模式（深色 / 浅色 / 跟随系统） -->
      <div class="space-y-2.5 pt-3 border-t border-white/10">
        <div>
          <label class="block text-xs font-medium text-zinc-200">外观主题</label>
          <p class="text-[11px] text-zinc-400 mt-0.5">
            点击即时预览亮/暗 Fluent 磨砂主题效果，保存后全设备同步生效
          </p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-1">
          <button
            v-for="opt in themeOptions"
            :key="opt.value"
            type="button"
            class="text-left rounded-xl p-3.5 border transition-all space-y-1.5"
            :class="
              portalForm.theme_mode === opt.value
                ? 'bg-sky-500/15 border-sky-400/60 ring-1 ring-sky-400/30'
                : 'bg-white/4 border-white/10 hover:bg-white/8'
            "
            @click="selectThemeMode(opt.value)"
          >
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <component :is="opt.icon" class="w-4 h-4 text-sky-400" />
                <span class="text-sm font-medium text-white">{{ opt.label }}</span>
              </div>
              <span
                v-if="portalForm.theme_mode === opt.value"
                class="w-2 h-2 rounded-full bg-sky-400"
              />
            </div>
            <p class="text-[11px] text-zinc-400">{{ opt.desc }}</p>
          </button>
        </div>

        <!-- 毛玻璃材质调节（全局实时生效） -->
        <div class="rounded-xl bg-black/25 border border-white/8 p-4 space-y-3 mt-2">
          <div class="flex items-center justify-between gap-2">
            <div>
              <div class="text-xs font-medium text-zinc-200">毛玻璃卡片与面板材质</div>
              <div class="text-[11px] text-zinc-400">自由拖动调节全站卡片、侧边栏与 Dock 栏的模糊程度和不透明度</div>
            </div>
            <button
              type="button"
              class="text-[11px] text-sky-300 hover:text-sky-200 shrink-0"
              @click="resetGlassDefaults"
            >
              恢复默认
            </button>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">毛玻璃模糊度 (Blur)</span>
                <span class="font-mono text-sky-300">{{ portalForm.glass_blur }} px</span>
              </div>
              <input
                v-model.number="portalForm.glass_blur"
                type="range"
                min="0"
                max="40"
                step="1"
                class="w-full accent-sky-400 cursor-pointer"
                @input="syncLiveWallpaperPreview"
              />
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="text-zinc-300">毛玻璃不透明度 (Opacity)</span>
                <span class="font-mono text-sky-300">{{ portalForm.glass_opacity }}%</span>
              </div>
              <input
                v-model.number="portalForm.glass_opacity"
                type="range"
                min="10"
                max="95"
                step="1"
                class="w-full accent-sky-400 cursor-pointer"
                @input="syncLiveWallpaperPreview"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 3. 背景图像 / 壁纸配置 -->
      <div class="space-y-4 pt-3 border-t border-white/10">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <label class="block text-xs font-medium text-zinc-200">桌面背景图像 (Wallpaper)</label>
            <p class="text-[11px] text-zinc-400 mt-0.5">
              支持上传本地图片（≤15 MB）、填入在线图片直链，或选用内置氛围预设
            </p>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="uploadingWallpaper"
              class="px-3 py-1.5 rounded-xl bg-sky-500/20 hover:bg-sky-500/30 text-sky-300 text-xs font-medium inline-flex items-center gap-1.5 disabled:opacity-50"
              @click="wallpaperInputRef?.click()"
            >
              <Upload class="w-3.5 h-3.5" />
              <span>{{ uploadingWallpaper ? '上传中...' : '上传本地壁纸' }}</span>
            </button>
            <input
              ref="wallpaperInputRef"
              type="file"
              accept="image/jpeg,image/png,image/webp,image/gif,image/avif"
              class="hidden"
              @change="handleWallpaperFileChange"
            />
            <button
              v-if="portalForm.wallpaper_url"
              type="button"
              class="px-3 py-1.5 rounded-xl bg-white/8 hover:bg-rose-500/20 text-zinc-300 hover:text-rose-300 text-xs inline-flex items-center gap-1"
              @click="handleClearWallpaper"
            >
              <Trash2 class="w-3.5 h-3.5" />
              <span>恢复默认</span>
            </button>
          </div>
        </div>

        <!-- 内置精选氛围预设 -->
        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
          <button
            v-for="preset in WALLPAPER_PRESETS"
            :key="preset.id || 'default'"
            type="button"
            class="group relative h-16 rounded-xl overflow-hidden border transition-all text-left"
            :class="
              portalForm.wallpaper_url === preset.id
                ? 'border-sky-400 ring-2 ring-sky-400/40 scale-[1.02]'
                : 'border-white/12 hover:border-white/30'
            "
            @click="selectPreset(preset.id)"
          >
            <div
              class="absolute inset-0"
              :style="{ background: portal.resolvedTheme === 'light' ? preset.lightBg : preset.darkBg }"
            />
            <span
              class="keep-light-text absolute inset-x-0 bottom-0 px-2 py-1 text-[11px] font-medium text-white bg-gradient-to-t from-black/65 to-transparent"
            >
              {{ preset.label }}
            </span>
          </button>
        </div>

        <!-- 在线图片 URL 输入 -->
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">自定义背景图像地址 (本地上传后自动填充，也可填入 https:// 图片直链)</label>
          <div class="flex gap-2">
            <input
              v-model="portalForm.wallpaper_url"
              placeholder="例如 https://images.unsplash.com/... 或留空使用默认氛围"
              class="flex-1 rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-sky-400"
              @input="syncLiveWallpaperPreview"
            />
          </div>
        </div>

        <!-- 壁纸实时调节滑块（仅当使用图片壁纸时展示） -->
        <div
          v-if="hasCustomImage"
          class="rounded-xl bg-black/25 border border-white/8 p-4 grid grid-cols-1 sm:grid-cols-2 gap-4"
        >
          <div class="space-y-1.5">
            <div class="flex items-center justify-between text-xs">
              <span class="text-zinc-300">背景模糊度 (Blur)</span>
              <span class="font-mono text-sky-300">{{ portalForm.wallpaper_blur }} px</span>
            </div>
            <input
              v-model.number="portalForm.wallpaper_blur"
              type="range"
              min="0"
              max="24"
              step="1"
              class="w-full accent-sky-400 cursor-pointer"
              @input="syncLiveWallpaperPreview"
            />
          </div>

          <div class="space-y-1.5">
            <div class="flex items-center justify-between text-xs">
              <span class="text-zinc-300">背景遮罩浓度 (增强文字对比)</span>
              <span class="font-mono text-sky-300">{{ portalForm.wallpaper_dim }}%</span>
            </div>
            <input
              v-model.number="portalForm.wallpaper_dim"
              type="range"
              min="0"
              max="80"
              step="5"
              class="w-full accent-sky-400 cursor-pointer"
              @input="syncLiveWallpaperPreview"
            />
          </div>
        </div>
      </div>

      <div class="pt-2">
        <button
          type="submit"
          :disabled="savingPortal"
          class="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium text-sm transition-colors disabled:opacity-50"
        >
          {{ savingPortal ? '保存中...' : '保存门户设置' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { Monitor, Moon, Sun, Trash2, Upload } from 'lucide-vue-next'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { isImageWallpaper, WALLPAPER_PRESETS, type ThemeMode } from '@/utils/theme'

const portal = usePortalStore()
const toast = useToastStore()

const savingPortal = ref(false)
const uploadingWallpaper = ref(false)
const wallpaperInputRef = ref<HTMLInputElement | null>(null)

const themeOptions: { value: ThemeMode; label: string; desc: string; icon: typeof Moon }[] = [
  { value: 'dark', label: '深色模式', desc: '深邃星空亚克力，夜间护眼通透', icon: Moon },
  { value: 'light', label: '浅色模式', desc: '明亮晨曦 Mica 磨砂，清爽高对比', icon: Sun },
  { value: 'system', label: '跟随系统', desc: '自动跟随操作系统日夜外观切换', icon: Monitor },
]

const portalForm = reactive({
  title: portal.settings.title,
  greeting: portal.settings.greeting,
  clock_24h: portal.settings.clock_24h,
  app_launch_mode: portal.settings.app_launch_mode || 'modal',
  theme_mode: (portal.settings.theme_mode || 'dark') as ThemeMode,
  wallpaper_url: portal.settings.wallpaper_url || '',
  wallpaper_blur: portal.settings.wallpaper_blur ?? 0,
  wallpaper_dim: portal.settings.wallpaper_dim ?? 35,
  glass_blur: portal.settings.glass_blur ?? 24,
  glass_opacity: portal.settings.glass_opacity ?? 45,
})

const hasCustomImage = computed(() => isImageWallpaper(portalForm.wallpaper_url))

watch(
  () => portal.settings,
  (s) => {
    portalForm.title = s.title
    portalForm.greeting = s.greeting
    portalForm.clock_24h = s.clock_24h
    portalForm.app_launch_mode = s.app_launch_mode === 'fullscreen' ? 'fullscreen' : 'modal'
    portalForm.theme_mode = (s.theme_mode === 'light' || s.theme_mode === 'system' ? s.theme_mode : 'dark') as ThemeMode
    portalForm.wallpaper_url = s.wallpaper_url || ''
    portalForm.wallpaper_blur = s.wallpaper_blur ?? 0
    portalForm.wallpaper_dim = s.wallpaper_dim ?? 35
    portalForm.glass_blur = s.glass_blur ?? 24
    portalForm.glass_opacity = s.glass_opacity ?? 45
  },
  { immediate: true },
)

function syncLiveWallpaperPreview() {
  portal.settings = {
    ...portal.settings,
    theme_mode: portalForm.theme_mode,
    wallpaper_url: portalForm.wallpaper_url,
    wallpaper_blur: portalForm.wallpaper_blur,
    wallpaper_dim: portalForm.wallpaper_dim,
    glass_blur: portalForm.glass_blur,
    glass_opacity: portalForm.glass_opacity,
  }
}

function resetGlassDefaults() {
  portalForm.glass_blur = 24
  portalForm.glass_opacity = 45
  syncLiveWallpaperPreview()
}

function selectThemeMode(mode: ThemeMode) {
  portalForm.theme_mode = mode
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
    toast.success('自定义背景图片已上传并生效')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '上传壁纸失败')
  } finally {
    uploadingWallpaper.value = false
  }
}

async function handleClearWallpaper() {
  try {
    await portal.clearWallpaper()
    portalForm.wallpaper_url = ''
    toast.success('已恢复默认背景')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '清除背景失败')
  }
}

async function savePortalConfig() {
  savingPortal.value = true
  try {
    await portal.saveSettings({ ...portalForm })
    toast.success('门户与主题设置已保存')
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '保存失败')
  } finally {
    savingPortal.value = false
  }
}
</script>
