<template>
  <MyAmbientBackground
    :theme="portal.resolvedTheme"
    :wallpaper="portal.settings.wallpaper_url || ''"
    :blur="portal.settings.wallpaper_blur ?? 0"
    :dim="portal.settings.wallpaper_dim ?? 35"
    :dots="true"
  />
</template>

<script setup lang="ts">
import { MyAmbientBackground } from '@mingyue-ui/vue'
import { usePortalStore } from '@/stores/portal'

const portal = usePortalStore()
</script>
