<template>
  <WidgetFrame :widget="widget" :title="note ? noteName(note) : t('notes.sticky')"
    :open-label="t('notes.open')" @open="openOriginal">
    <div v-if="floating.issue" class="flex gap-2 px-4 py-2 items-center text-warning text-xs" role="alert">
      <span>{{ t(`notes.${floating.issue}`) }}</span>
      <MyButton variant="ghost" size="icon-sm" :title="t('common.refresh')" :aria-label="t('common.refresh')"
        :disabled="floating.loading" @click="floating.refresh()"><RefreshCw class="size-4" /></MyButton>
    </div>
    <div v-if="note && lines.length" :key="note.id" class="sticky-lines">
      <template v-for="{ block, index } in lines" :key="index">
        <button v-if="block.kind === 'check'" type="button" class="sticky-check"
          role="checkbox" :aria-checked="!!block.checked" :aria-label="block.text || t('notes.check')"
          :disabled="floating.locked" @click="floating.toggle(index)">
          <CircleCheck v-if="block.checked" class="my-accent-text" />
          <Circle v-else class="text-muted" />
          <span>{{ block.text }}</span>
        </button>
        <a v-else-if="block.kind === 'file'" class="flex items-center gap-2 my-accent-text py-1"
          :href="'/api/v1/notes/files/' + block.file_id" :download="files.get(block.file_id!)">
          <Paperclip class="size-3.5 shrink-0" /><span class="truncate">{{ files.get(block.file_id!) }}</span>
        </a>
        <FileReferenceCard v-else-if="block.kind === 'reference' && block.reference" :name="block.reference.name"
          :size="block.reference.size" :path="block.reference.path"
          :url="floating.referenceURLs.get(block.reference.path)" class="my-1" />
        <p v-else>{{ block.text }}</p>
      </template>
    </div>
    <p v-else-if="!note && floating.loading" class="text-sm p-3 text-muted">{{ t('common.loading') }}</p>
    <div v-if="checks.length" class="sticky-progress">
      <ListChecks class="size-4" /><span>{{ completed }}/{{ checks.length }}</span>
      <span class="progress-track"><span :style="{ width: (100 * completed / checks.length) + '%' }" /></span>
    </div>
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MyButton } from '@mingyue-ui/vue'
import { Circle, CircleCheck, ListChecks, Paperclip, RefreshCw } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { useFloatingNoteStore } from '@/stores/floatingNote'
import type { WidgetInstance } from '@/stores/widgets'
import { usePortalStore } from '@/stores/portal'
import { noteName } from '@/utils/notes'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import WidgetFrame from '@/components/widgets/WidgetFrame.vue'

defineProps<{ widget: WidgetInstance }>()

const floating = useFloatingNoteStore()
const portal = usePortalStore()
const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const note = computed(() => floating.note)
const files = computed(() => new Map(note.value?.files.map(file => [file.id, file.name])))
const lines = computed(() => {
  const draft = note.value
  if (!draft) return []
  const items = draft.blocks.map((block, index) => ({ block, index }))
  // Don't repeat a plain first line when it already supplies the heading. Keep checks actionable.
  const start = items.findIndex(({ block }) => block.kind !== 'text' || block.text?.trim())
  const skipTitle = !draft.title.trim() && items[start]?.block.kind === 'text'
  const rows = start < 0 ? [] : items.slice(start + Number(skipTitle))
  while (rows.at(-1)?.block.kind === 'text' && !rows.at(-1)?.block.text?.trim()) rows.pop()
  return rows
})
const checks = computed(() => note.value?.blocks.filter(block => block.kind === 'check') ?? [])
const completed = computed(() => checks.value.filter(block => block.checked).length)

function openOriginal() {
  const path = '/apps/notes'
  floating.requestOpen()
  if (portal.activeModalAppPath === path) return
  if (route.path === path) portal.closeModalApp()
  else if (!portal.isMobile && portal.settings.app_launch_mode !== 'fullscreen') portal.openModalApp(path)
  else void router.push(path)
}

function refreshWhenVisible() {
  if (!document.hidden) void floating.refresh()
}
onMounted(() => window.addEventListener('focus', refreshWhenVisible))
onBeforeUnmount(() => window.removeEventListener('focus', refreshWhenVisible))
</script>

<style scoped>
.sticky-check:focus-visible { outline: 2px solid var(--my-accent-top); outline-offset: -2px; }
.sticky-lines {
  padding: .625rem .875rem;
  font-size: .875rem;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.sticky-lines p, .sticky-check span {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.55;
  min-height: 1.55em;
}
.sticky-lines p { margin: .25rem .375rem; }
.sticky-check {
  display: flex;
  align-items: flex-start;
  width: 100%;
  text-align: start;
  padding: .375rem;
  gap: .625rem;
  cursor: pointer;
  border-radius: .5rem;
}
.sticky-check svg { width: 1rem; height: 1rem; flex: none; margin-top: .18rem; }
.sticky-check:hover { background: var(--my-canvas-surface-hover); }
.sticky-check[aria-checked=true] span { text-decoration: line-through; color: var(--my-fg-muted); }
.sticky-progress {
  margin-top: auto;
  display: flex;
  align-items: center;
  gap: .5rem;
  border-top: 1px solid var(--my-canvas-border);
  font-size: .75rem;
  font-variant-numeric: tabular-nums;
  color: var(--my-fg-muted);
  padding: .625rem 1.25rem;
}
.progress-track, .progress-track > span { height: .25rem; border-radius: 1rem; }
.progress-track { flex: 1; margin-left: .25rem; background: var(--my-canvas-border); }
.progress-track > span { display: block; background: var(--my-accent-top); }
</style>
