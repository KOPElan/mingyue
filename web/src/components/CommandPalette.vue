<template>
  <MyModal v-model:open="portal.paletteOpen" :title="t('palette.title')" :close-label="t('common.close')"
    width="38rem" :surface-opacity="0.94" :z-index="70" @keydown="onShortcut">
    <template #header>
      <div class="my-search global-search min-w-0 flex-1" data-size="lg">
        <Search class="size-4 my-accent-text shrink-0" aria-hidden="true" />
        <input ref="field" v-model="input" type="text" role="combobox" data-my-autofocus
          :aria-label="t('palette.title')" aria-autocomplete="list" aria-expanded="true"
          :aria-controls="listId" :aria-activedescendant="active && optionId(active)"
          autocomplete="off" autocapitalize="off" :spellcheck="false" :placeholder="t('palette.placeholder')"
          @keydown="onInputKeydown" />
        <MyButton v-if="input" variant="ghost" size="icon-xs" :aria-label="t('common.clear')" @click="clear">
          <X class="size-3.5" />
        </MyButton>
      </div>
    </template>

    <div class="search-results">
      <div :id="listId" role="listbox" :aria-label="t('palette.title')" :aria-busy="pending">
        <section v-for="group in groups" :key="group.label" role="group" :aria-label="t(group.label)" class="mb-3 last:mb-0">
          <h3 class="my-xs my-muted font-medium px-2.5 mb-1">{{ t(group.label) }}</h3>
          <button v-for="entry in group.items" :key="entry.id" :id="optionId(entry)"
            type="button" role="option" tabindex="-1" class="my-menu-item rounded-xl"
            :aria-selected="entry.id === active?.id"
            @mousemove="selected = entry.id" @mousedown.prevent @click="select(entry)">
            <span class="my-menu-item-main flex-1">
              <AppIcon v-if="entry.app" :icon="entry.app.icon" :accent="entry.app.accent" size="sm" />
              <span v-else class="grid size-8 shrink-0 place-items-center my-accent-text">
                <component :is="entry.icon" class="size-[1.1rem]" aria-hidden="true" />
              </span>
              <span class="flex min-w-0 flex-col">
                <span class="truncate text-fg text-sm font-medium" :title="entry.title"><MatchText :text="entry.title" /></span>
                <span v-if="entry.subtitle" class="truncate my-xs my-muted" :title="entry.subtitle"><MatchText :text="entry.subtitle" /></span>
              </span>
            </span>
            <MyBadge v-if="entry.badge" class="max-w-[32%] shrink-0"><span class="truncate">{{ entry.badge }}</span></MyBadge>
            <CornerDownLeft v-else-if="entry.id === active?.id" class="hidden sm:block size-3.5 shrink-0 my-accent-text" aria-hidden="true" />
          </button>
        </section>
      </div>
      <div role="status" class="my-xs my-muted flex items-center justify-center gap-2 empty:hidden py-4">
        <template v-if="pending"><LoaderCircle class="size-4 animate-spin" />{{ t('palette.loading') }}</template>
        <template v-else-if="failed">
          {{ t('palette.failed') }}
          <MyButton variant="secondary" size="xs" class="shrink-0" @click="retry">{{ t('window.retry') }}</MyButton>
        </template>
        <template v-else-if="tooLong">{{ t('palette.tooLong') }}</template>
        <template v-else-if="!groups.length">{{ t('palette.empty') }}</template>
      </div>
    </div>
    <template #footer>
      <div class="hidden sm:flex items-center gap-2 my-xs my-muted">
        <kbd class="my-kbd">↑ ↓</kbd>{{ t('palette.select') }}
        <kbd class="my-kbd">↵</kbd>{{ t('palette.open') }}
        <kbd class="my-kbd">Esc</kbd>{{ t('common.close') }}
      </div>
    </template>
  </MyModal>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { MyBadge, MyButton, MyModal } from '@mingyue-ui/vue'
import { CornerDownLeft, LoaderCircle, Search, X } from 'lucide-vue-next'
import AppIcon from '@/components/AppIcon.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useGlobalSearch } from '@/search/useGlobalSearch'
import type { SearchEntry } from '@/search/sources'

const { t } = useI18n()
const portal = usePortalStore()
const { input, query, pending, failed, tooLong, groups, refresh } = useGlobalSearch()
const field = ref<HTMLInputElement>()
const listId = useId()
const optionId = (entry: SearchEntry) => listId + '-' + entry.id
const entries = computed(() => groups.value.flatMap(g => g.items))
const selected = ref('')
const active = computed(() => entries.value.find(e => e.id === selected.value) ?? entries.value[0])

// Keep snippets as text nodes, including punctuation and literal HTML in notes.
function MatchText({ text }: { text: string }) {
  const term = query.value
  if (!term) return text
  const index = text.toLowerCase().indexOf(term.toLowerCase())
  if (index < 0) return text
  const end = index + term.length
  return [text.slice(0, index), h('mark', { class: 'rounded-sm bg-(--my-accent-soft-bg) text-fg font-semibold' }, text.slice(index, end)), text.slice(end)]
}

watch([query, () => portal.paletteOpen], () => {
  selected.value = ''
  document.getElementById(listId)?.scrollIntoView?.({ block: 'start' })
}, { flush: 'post' })

function clear() {
  input.value = ''
  field.value?.focus()
}
function retry() {
  field.value?.focus()
  refresh()
}
function select(entry: SearchEntry) {
  if (!portal.paletteOpen || !entries.value.includes(entry)) return
  portal.paletteOpen = false
  entry.open()
}

function onInputKeydown(event: KeyboardEvent) {
  if (event.isComposing || !active.value) return
  if (event.key === 'Enter') {
    event.preventDefault()
    if (!event.repeat) select(active.value)
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    const list = entries.value
    const step = event.key === 'ArrowDown' ? 1 : -1
    const next = list[(list.indexOf(active.value) + step + list.length) % list.length]!
    selected.value = next.id
    document.getElementById(optionId(next))?.scrollIntoView?.({ block: 'nearest' })
  }
}

function onShortcut(event: KeyboardEvent) {
  if (event.isComposing || event.defaultPrevented || !(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'k') return
  event.preventDefault()
  if (!event.repeat) portal.paletteOpen = !portal.paletteOpen
}

onMounted(() => window.addEventListener('keydown', onShortcut))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onShortcut)
  portal.paletteOpen = false
})
</script>

<style scoped>
/* Anchor the search field as the results change. MyModal supplies the glass,
   safe-area/keyboard bounds, focus handling and the scroll container. */
:global(body > .my-modal-backdrop:has(.global-search)) {
  align-items: flex-start;
  padding-top: max(var(--my-safe-top), min(14vh, 9rem)) !important;
}
:global(.my-modal-panel:has(.global-search)) {
  --my-modal-padding: 1rem;
}
.global-search input { font-size: .9rem; }
.search-results { max-height: min(26rem, 54dvh); }
.search-results [aria-selected="true"] { background: var(--my-accent-soft-bg); }
@media (max-width: 639px), (max-height: 560px) {
  :global(body > .my-modal-backdrop:has(.global-search)) {
    padding-top: max(var(--my-safe-top), .75rem) !important;
  }
  :global(.my-modal-panel:has(.global-search)) {
    --my-modal-padding: .75rem;
  }
  .global-search input { font-size: 1rem; }
}
</style>
