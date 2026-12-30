<template>
  <AppHeaderSearch v-model="query" :placeholder="t('notes.search')" @focus="onSearchFocus" />
  <MyPanel class="notes flex flex-1 min-h-0 min-w-0 overflow-hidden rounded-2xl">
    <aside v-if="!narrow || !current" class="library flex flex-col min-h-0 min-w-0" :aria-label="t('app.notes.title')">
      <div class="p-3.5 pb-2">
        <div class="flex items-center justify-between gap-2">
          <MySegmented size="sm" :model-value="archived ? 'archive' : 'all'"
            :options="[{ value: 'all', label: t('notes.all') }, { value: 'archive', label: t('notes.archived') }]"
            @update:model-value="changeTab($event === 'archive')">
            <template #item-icon="{ option }">
              <component :is="option.value === 'archive' ? Archive : Notebook" class="size-3.5" />
            </template>
          </MySegmented>
          <MyButton variant="soft" size="icon" :title="t('notes.new')" :aria-label="t('notes.new')"
            :disabled="busy || uploading" @click="create">
            <SquarePen class="size-[17px]" />
          </MyButton>
        </div>
      </div>
      <div class="overflow-y-auto flex-1 min-h-0 px-2.5 pb-3" :aria-busy="loading">
        <div v-if="loadFailed" class="text-center text-sm text-muted p-6 space-y-3">
          <p>{{ t('notes.loadFailed') }}</p>
          <MyButton size="sm" @click="refresh">{{ t('notes.retry') }}</MyButton>
        </div>
        <template v-else-if="list.length">
          <button v-for="row in list" :key="row.id" type="button" class="note-row"
            :aria-current="current?.id === row.id ? 'true' : undefined" :disabled="busy || uploading" @click="open(row.id)">
            <span class="flex items-center gap-2">
              <Pin v-if="row.pinned" class="size-3.5 shrink-0 text-warning fill-current" />
              <span class="text-[.9375rem] font-semibold truncate">{{ noteName(row) }}</span>
            </span>
            <span v-if="snippet(row)" class="block truncate text-[.8125rem] text-muted mt-1">{{ snippet(row) }}</span>
            <span class="flex items-center gap-3 mt-2 text-xs text-muted tabular-nums">
              <time :datetime="new Date(row.updated_at).toISOString()">{{ date(row.updated_at) }}</time>
              <span v-if="row.checks" class="flex items-center gap-1" :class="{ 'text-success': row.checks === row.completed }">
                <ListChecks class="size-3.5" />{{ row.completed }}/{{ row.checks }}
              </span>
              <span v-if="row.files" class="flex items-center gap-1"><Paperclip class="size-3" />{{ row.files }}</span>
            </span>
          </button>
        </template>
        <p v-else-if="loading || !narrow || query.trim()" class="text-center text-muted text-xs p-6">
          {{ loading ? t('common.loading') : query.trim() ? t('notes.noResults') : archived ? t('notes.noArchived') : t('notes.none') }}
        </p>
        <div v-else class="welcome h-full"><WelcomeNote :archived="archived" @new="create" /></div>
      </div>
    </aside>

    <section v-if="current" class="relative flex flex-col min-w-0 min-h-0 flex-1"
      @dragover.prevent @drop.prevent="!busy && editor?.drop($event)">
      <div class="note-tools flex gap-1 items-center shrink-0">
        <MyButton v-if="narrow" variant="ghost" size="icon" :aria-label="t('common.back')" :title="t('common.back')"
          :disabled="busy || uploading" @click="open()"><ChevronLeft class="size-5" /></MyButton>
        <MyButton :variant="editor?.checklist ? 'soft' : 'ghost'" :size="narrow ? 'icon' : 'sm'"
          :aria-label="t('notes.checklist')" :aria-pressed="editor?.checklist" :title="t('notes.checklist')"
          :disabled="busy" @mousedown.prevent @click="editor?.toggle()">
          <ListChecks class="size-[18px]" /><span v-if="!narrow">{{ t('notes.checklist') }}</span>
        </MyButton>
        <MyButton variant="ghost" :size="narrow ? 'icon' : 'sm'" :title="t('notes.attach')" :aria-label="t('notes.attach')"
          :disabled="busy || uploading" @mousedown.prevent @click="editor?.attach()">
          <Paperclip class="size-4" /><span v-if="!narrow">{{ t('notes.attach') }}</span>
        </MyButton>
        <MyButton variant="ghost" size="icon" :title="t('files.referenceServer')" :aria-label="t('files.referenceServer')"
          aria-haspopup="dialog" :disabled="busy || uploading" @mousedown.prevent @click="editor?.reference()">
          <Link2 class="size-[18px]" />
        </MyButton>
        <MyButton variant="ghost" :size="narrow ? 'icon' : 'sm'" :title="t('agents.delegate')"
          :aria-label="t('agents.delegate')" aria-haspopup="dialog" :disabled="busy || uploading || !hasTaskContent"
          @click="delegate">
          <Bot class="size-[18px]" /><span class="agent-label">Agent</span>
        </MyButton>
        <span class="flex-1" />
        <span v-if="!issue" role="status" :title="statusText" :aria-label="statusText"
          class="flex items-center text-xs text-muted gap-1 mr-2">
          <LoaderCircle v-if="uploading || dirty || saving" class="size-3.5 animate-spin" />
          <Check v-else-if="current.revision" class="size-3.5" />
          <span class="hidden lg:inline">{{ statusText }}</span>
        </span>
        <span class="tools-divider" />
        <AddWidgetButton v-if="!current.archived" kind="note" :target="current.id" :label="floatLabel"
          :aria-pressed="isFloating" :disabled="!isFloating && toolsDisabled" @activate="showFloating" />
        <MyButton :variant="current.pinned ? 'soft' : 'ghost'" size="icon"
          :title="pinLabel" :aria-label="pinLabel" :aria-pressed="current.pinned" :disabled="toolsDisabled" @click="toggleFlag('pinned')">
          <Pin class="size-4" :class="{ 'fill-current': current.pinned }" />
        </MyButton>
        <MyButton variant="ghost" size="icon" :title="archiveLabel" :aria-label="archiveLabel"
          :disabled="toolsDisabled" @click="toggleFlag('archived')">
          <component :is="current.archived ? ArchiveRestore : Archive" class="size-4" />
        </MyButton>
        <MyButton variant="ghost" size="icon" :title="t('notes.remove')" :aria-label="t('notes.remove')"
          :disabled="toolsDisabled" @click="remove"><Trash2 class="size-4" /></MyButton>
      </div>
      <div :key="editorKey" class="note-scroll flex flex-col min-h-0 flex-1 overflow-y-auto" :inert="busy || undefined"
        @keydown.esc.stop @keydown.ctrl.s.prevent="flush" @keydown.meta.s.prevent="flush">
        <div class="sheet flex flex-1 flex-col w-full min-w-0 mx-auto">
          <input ref="titleField" class="note-title" :value="current.title" :placeholder="t('notes.title')"
            :aria-label="t('notes.title')" maxlength="256"
            @input="edit({ title: ($event.target as HTMLInputElement).value })"
            @keydown.enter="enterBody" @paste="editor?.pasteFromTitle($event)" />
          <div class="flex flex-wrap items-center gap-3 mb-5 text-xs text-muted tabular-nums">
            <time v-if="current.updated_at">{{ date(current.updated_at, true) }}</time>
            <span v-else>{{ date(Date.now(), true) }}</span>
            <span v-if="checks.length" class="inline-flex items-center gap-1">
              <ListChecks class="size-3.5" />{{ checks.filter(b => b.checked).length }}/{{ checks.length }}
            </span>
            <span v-if="current.files.length" class="inline-flex items-center gap-1">
              <Paperclip class="size-3" />{{ current.files.length }}
            </span>
            <span v-if="referenceCount" class="inline-flex items-center gap-1">
              <Link2 class="size-3" />{{ referenceCount }}
            </span>
          </div>
          <NoteEditor ref="editor" :blocks="current.blocks" :files="current.files" :reference-urls="referenceURLs" @uploading="uploading = $event"
            @edit="(blocks, files) => edit({ blocks, files })" />
        </div>
      </div>
      <div v-if="issue" role="alert" class="note-alert flex items-center justify-between gap-3 text-sm text-warning px-4 py-2">
        <span>{{ t(`notes.${issue}`) }}</span>
        <MyButton v-if="issue === 'conflict'" size="sm" @click="reload">{{ t('notes.reload') }}</MyButton>
        <MyButton v-else size="sm" :disabled="saving" @click="flush">{{ t('notes.retry') }}</MyButton>
      </div>
    </section>
    <section v-else-if="!narrow" class="welcome flex-1 min-w-0 overflow-y-auto">
      <LoaderCircle v-if="loading || busy" class="size-6 text-muted animate-spin" />
      <WelcomeNote v-else-if="!list.length && !query.trim() && !loadFailed" :archived="archived" @new="create" />
      <div v-else class="flex flex-col items-center gap-3 text-muted text-sm">
        <NotebookPen class="size-8" />
        {{ list.length ? t('notes.select') : loadFailed ? t('notes.loadFailed') : t('notes.noResults') }}
      </div>
    </section>
  </MyPanel>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  Archive, ArchiveRestore, Bot, Check, ChevronLeft, Link2, ListChecks, LoaderCircle,
  Notebook, NotebookPen, Paperclip, Pin, SquarePen, Trash2,
} from 'lucide-vue-next'
import { MyButton, MyPanel, MySegmented, useAppHeader, useBreakpoint } from '@mingyue-ui/vue'
import type { Schemas } from '@/api/client'
import AppHeaderSearch from '@/components/AppHeaderSearch.vue'
import AddWidgetButton from '@/components/widgets/AddWidgetButton.vue'
import NoteEditor from '@/components/notes/NoteEditor.vue'
import WelcomeNote from '@/components/notes/WelcomeNote.vue'
import { useAppRecord } from '@/composables/useAppNavigation'
import { useNotes } from '@/composables/useNotes'
import { noteName, noteTaskSnapshot } from '@/utils/notes'
import { useAgentTask } from '@/stores/agentTask'
import { useFloatingNoteStore } from '@/stores/floatingNote'
import { useI18n } from '@/i18n'

const { t, locale } = useI18n()
const narrow = useBreakpoint('md')
const floating = useFloatingNoteStore()
const { openAgentTask } = useAgentTask()
const editor = ref<InstanceType<typeof NoteEditor>>()
const { readRecord, syncModalRecord } = useAppRecord('/apps/notes', () => void requestRecord(readRecord()))
const {
  query, archived, list, current, referenceURLs, editorKey, loading, loadFailed, busy, uploading, saving, dirty,
  issue, flush, open, create, edit, showFloating, changeTab, refresh, toggleFlag, remove, reload, requestRecord,
} = useNotes(narrow, index => editor.value?.checkLine(index), readRecord)
const isFloating = computed(() => current.value?.id === floating.id)
const floatLabel = computed(() => t(isFloating.value ? 'notes.unfloat' : 'notes.float'))
const titleField = ref<HTMLInputElement>()
const pinLabel = computed(() => t(current.value?.pinned ? 'notes.unpin' : 'notes.pin'))
const archiveLabel = computed(() => t(current.value?.archived ? 'notes.restore' : 'notes.archive'))
const toolsDisabled = computed(() => busy.value || uploading.value || !!issue.value || !(current.value?.revision || dirty.value))
const checks = computed(() => current.value?.blocks.filter(b => b.kind === 'check') ?? [])
const referenceCount = computed(() => current.value?.blocks.filter(b => b.kind === 'reference').length ?? 0)
const hasTaskContent = computed(() => !!current.value?.title.trim() ||
  current.value?.blocks.some(b => b.file_id || b.reference || b.text?.trim()))
const statusText = computed(() => t(uploading.value ? 'notes.uploading' : saving.value || dirty.value
  ? 'common.saving' : current.value?.revision ? 'notes.saved' : 'notes.auto'))

useAppHeader({ refresh: { handler: refresh, loading } })

function delegate() {
  if (!current.value || !hasTaskContent.value) return
  openAgentTask(noteTaskSnapshot(current.value))
}

function onSearchFocus() {
  if (narrow.value && current.value) void open()
}

// On fullscreen handoff an edited draft will be flushed by the closing window.
// An untouched blank, however, has no server record to request.
watch([busy, () => current.value?.id, dirty], () => {
  if (busy.value) return
  const note = current.value
  syncModalRecord(!note ? {} : note.revision || dirty.value ? { note: note.id } : { new: '1' })
})

watch([busy, editorKey], () => {
  const field = titleField.value
  if (!field || busy.value || current.value?.revision !== 0 || dirty.value) return
  // Initial launch keeps the window hidden until the loader resolves.
  if (field.closest('.app-launch-pending')) requestAnimationFrame(() => field.focus())
  else field.focus()
}, { flush: 'post' })

function enterBody(event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  editor.value?.focus()
}

function snippet(row: Schemas['NoteSummary']) {
  return row.preview.split('\n').slice(row.title.trim() ? 0 : 1).join('  ')
}

function date(timestamp: number, full = false) {
  const time = new Date(timestamp)
  return full ? time.toLocaleString(locale.value, { dateStyle: 'medium', timeStyle: 'short' })
    : time.toDateString() === new Date().toDateString() ? time.toLocaleTimeString(locale.value, { timeStyle: 'short' })
    : time.toLocaleDateString(locale.value, { month: 'short', day: 'numeric' })
}
</script>

<style scoped>
.library {
  width: clamp(17.25rem, 24vw, 21rem);
  border-right: 1px solid var(--my-canvas-border);
  background: var(--my-canvas-sub);
}
.note-row {
  display: block;
  text-align: start;
  width: 100%;
  padding: .875rem 1rem;
  border: 1px solid transparent;
  border-radius: .875rem;
  cursor: pointer;
  margin-top: .25rem;
}
.note-row:hover { background: var(--my-canvas-surface-hover); }
.note-row[aria-current] {
  background: color-mix(in srgb, var(--my-accent-top) 13%, transparent);
  border-color: color-mix(in srgb, var(--my-accent-top) 24%, transparent);
}
/* Keep the editor viewport and scroll position stable throughout retries. */
.note-scroll { scroll-padding-bottom: 6rem; }
.note-alert {
  position: absolute;
  inset: auto 0 0;
  max-height: 40%;
  overflow-y: auto;
  border-top: 1px solid var(--my-canvas-border);
  background: color-mix(in srgb, var(--my-warning-text) 6%, var(--my-bg));
}
.note-alert .my-btn { flex-shrink: 0; }
.note-tools { container-type: inline-size; padding: .875rem 1rem; border-bottom: 1px solid var(--my-canvas-border); }
.agent-label { display: none; }
@container (min-width: 42rem) {
  .agent-label { display: inline; }
}
@container (max-width: 26rem) {
  .note-tools .my-btn { flex: 0 1 2.25rem; min-width: 0; padding-inline: 0; }
  .note-tools .my-btn span { display: none; }
  .note-tools [role=status] { display: none; }
}
.tools-divider { height: 1.125rem; border-left: 1px solid var(--my-canvas-border); margin: 0 .25rem; }
.welcome { display: grid; place-items: center; padding: 2rem 1rem; }
.sheet { max-width: 50rem; padding: clamp(1.5rem, 4vw, 3.5rem) clamp(1.5rem, 4vw, 3.25rem) 2rem; }
.note-title {
  width: 100%;
  font-size: clamp(1.5rem, 2vw, 1.875rem);
  font-weight: 650;
  letter-spacing: -.025em;
  outline: none;
  color: var(--my-fg);
  caret-color: var(--my-accent-top);
  margin-bottom: .5rem;
}
.note-title::placeholder { color: var(--my-fg-subtle); }
@media (max-width: 767px) {
  .library { width: 100%; border-right: none; }
  .sheet { padding: 1.5rem 1.125rem; }
  .note-tools { padding: .625rem; }
  .tools-divider { display: none; }
}
@media (max-width: 380px) {
  .note-tools { padding-inline: .375rem; gap: 0; }
  .note-tools [role=status] { margin-right: .125rem; }
}
</style>
