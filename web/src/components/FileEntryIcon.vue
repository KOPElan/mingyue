<template>
  <Folder v-if="item.is_dir" :size="size ?? 18" class="text-amber-400 fill-amber-400/25 shrink-0" />
  <ImageIcon v-else-if="item.category === 'image'" :size="size ?? 17" class="text-pink-400 fill-pink-400/15 shrink-0" />
  <Film v-else-if="item.category === 'video'" :size="size ?? 17" class="text-violet-400 fill-violet-400/15 shrink-0" />
  <Music v-else-if="item.category === 'audio'" :size="size ?? 17" class="text-emerald-400 fill-emerald-400/15 shrink-0" />
  <FileCode v-else-if="item.category === 'text'" :size="size ?? 17" class="text-sky-400 fill-sky-400/15 shrink-0" />
  <FileArchive v-else-if="item.category === 'archive'" :size="size ?? 17" class="text-orange-400 fill-orange-400/15 shrink-0" />
  <FileText v-else :size="size ?? 17" class="text-zinc-400 fill-zinc-400/10 shrink-0" />
</template>

<script setup lang="ts">
import { FileArchive, FileCode, FileText, Film, Folder, Image as ImageIcon, Music } from 'lucide-vue-next'
import type { FileEntry } from '@/api/client'

defineProps<{ item: FileEntry; size?: number }>()
</script>
