<template>
  <div
    class="fixed inset-0 z-0 pointer-events-none overflow-hidden transition-colors duration-300"
    :class="isLight ? 'bg-[#edf2f8]' : 'bg-[#07080d]'"
  >
    <!-- 1. 自定义图片壁纸（上传本地图片或在线 URL） -->
    <template v-if="hasImageWallpaper">
      <div
        class="absolute inset-0 bg-cover bg-center bg-no-repeat transition-all duration-300"
        :style="imageLayerStyle"
      />
      <!-- 可调遮罩层，确保任意明暗壁纸上文字与卡片保持清晰可读 -->
      <div
        class="absolute inset-0 transition-all duration-300"
        :style="veilLayerStyle"
      />
    </template>

    <!-- 2. 内置精选渐变预设壁纸 -->
    <template v-else-if="activePreset">
      <div
        class="absolute inset-0 transition-all duration-500"
        :style="{ background: isLight ? activePreset.lightBg : activePreset.darkBg }"
      />
      <div
        class="absolute inset-0 transition-opacity duration-300"
        :class="isLight ? 'opacity-[0.06]' : 'opacity-[0.12]'"
        :style="{
          backgroundImage: isLight
            ? 'radial-gradient(rgba(15, 23, 42, 0.35) 1px, transparent 1px)'
            : 'radial-gradient(rgba(255, 255, 255, 0.22) 1px, transparent 1px)',
          backgroundSize: '44px 44px',
        }"
      />
    </template>

    <!-- 3. 默认星云 / Fluent Mica 氛围背景 -->
    <template v-else>
      <template v-if="isLight">
        <div class="absolute inset-0 bg-gradient-to-br from-[#e8f2ff] via-[#f4f7fb] to-[#e9eef6]" />
        <div
          class="absolute -top-[18%] -left-[12%] w-[58vw] h-[58vw] rounded-full bg-gradient-to-br from-sky-400/24 via-indigo-300/18 to-transparent blur-[110px]"
        />
        <div
          class="absolute -bottom-[22%] -right-[10%] w-[64vw] h-[64vw] rounded-full bg-gradient-to-tl from-cyan-300/22 via-violet-300/18 to-transparent blur-[120px]"
        />
        <div
          class="absolute top-[36%] left-[25%] w-[44vw] h-[34vw] -rotate-12 rounded-full bg-gradient-to-r from-transparent via-rose-200/25 to-transparent blur-[95px]"
        />
        <div
          class="absolute inset-0 opacity-[0.07]"
          style="
            background-image: radial-gradient(rgba(15, 23, 42, 0.32) 1px, transparent 1px);
            background-size: 44px 44px;
          "
        />
      </template>

      <template v-else>
        <div class="absolute inset-0 bg-gradient-to-br from-[#101322] via-[#090a10] to-[#05060a]" />
        <div
          class="absolute -top-[18%] -left-[12%] w-[58vw] h-[58vw] rounded-full bg-gradient-to-br from-sky-600/20 via-indigo-700/12 to-transparent blur-[110px]"
        />
        <div
          class="absolute -bottom-[22%] -right-[10%] w-[64vw] h-[64vw] rounded-full bg-gradient-to-tl from-cyan-600/16 via-violet-700/10 to-transparent blur-[120px]"
        />
        <div
          class="absolute top-[36%] left-[25%] w-[44vw] h-[34vw] -rotate-12 rounded-full bg-gradient-to-r from-transparent via-fuchsia-600/6 to-transparent blur-[95px]"
        />
        <div
          class="absolute inset-0 opacity-[0.13]"
          style="
            background-image: radial-gradient(rgba(255, 255, 255, 0.22) 1px, transparent 1px);
            background-size: 44px 44px;
          "
        />
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { usePortalStore } from '@/stores/portal'
import { getPresetById, isImageWallpaper } from '@/utils/theme'

const portal = usePortalStore()

const isLight = computed(() => portal.resolvedTheme === 'light')
const wallpaperUrl = computed(() => (portal.settings.wallpaper_url || '').trim())
const hasImageWallpaper = computed(() => isImageWallpaper(wallpaperUrl.value))
const activePreset = computed(() => {
  if (!wallpaperUrl.value.startsWith('preset:')) return null
  return getPresetById(wallpaperUrl.value)
})

const imageLayerStyle = computed(() => {
  const blur = Math.max(0, Math.min(24, portal.settings.wallpaper_blur ?? 0))
  return {
    backgroundImage: `url("${wallpaperUrl.value.replace(/"/g, '\\"')}")`,
    filter: blur > 0 ? `blur(${blur}px)` : 'none',
    transform: blur > 0 ? 'scale(1.06)' : 'scale(1)',
  }
})

const veilLayerStyle = computed(() => {
  const dim = Math.max(0, Math.min(80, portal.settings.wallpaper_dim ?? 35))
  const alpha = (dim / 100).toFixed(2)
  return {
    backgroundColor: isLight.value ? `rgba(241, 245, 249, ${alpha})` : `rgba(6, 8, 15, ${alpha})`,
  }
})
</script>
