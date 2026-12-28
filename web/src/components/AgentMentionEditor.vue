<template>
  <div
    ref="wrapperRef"
    class="relative rounded-xl my-subpanel transition-colors"
    :class="dragging ? '!border-violet-400/70 !bg-violet-500/10' : 'focus-within:!border-sky-400/50'"
    @dragover.prevent="dragging = true"
    @dragleave.prevent="onDragLeave"
    @drop.prevent="onDrop"
  >
    <!-- 轻量 contenteditable 内联胶囊编辑区（纯文本 + 不可拆分 @Agent 胶囊，彻底隔离普通 @ 符号） -->
    <div class="relative">
      <div
        v-if="isEmpty"
        class="pointer-events-none select-none absolute inset-x-3 top-2.5 text-sm text-zinc-500"
      >
        {{ placeholder }}
      </div>
      <div
        ref="editorRef"
        :contenteditable="!disabled"
        role="textbox"
        aria-multiline="true"
        aria-autocomplete="list"
        :aria-controls="showSuggestions ? menuId : undefined"
        :aria-activedescendant="showSuggestions ? `${menuId}-${activeIndex}` : undefined"
        spellcheck="false"
        class="w-full px-3 py-2.5 text-sm text-zinc-100 outline-none whitespace-pre-wrap break-words leading-relaxed"
        :class="[minHeightClass, disabled ? 'opacity-60 cursor-not-allowed' : '']"
        @input="onInput"
        @keydown="onKeydown"
        @keyup="onKeyup"
        @click="updateMentionQuery"
        @compositionstart="isComposing = true"
        @compositionend="onCompositionEnd"
        @paste="onPaste"
        @blur="onBlur"
      />
    </div>

    <!-- 浮层：输入 @ 时弹出的 Agent 选择菜单（Teleport 至 body 避免嵌套 backdrop-filter 导致毛玻璃失效） -->
    <Teleport to="body">
      <div
        v-if="showSuggestions"
        :id="menuId"
        role="listbox"
        :aria-labelledby="`${menuId}-label`"
        ref="menuRef"
        :style="menuStyle"
        class="fluent-popover my-popover my-menu fixed w-72 max-w-[calc(100vw-1.5rem)] max-h-60 overflow-y-auto z-[70]"
      >
        <div :id="`${menuId}-label`" class="my-menu-label">
          选择要触发的 Agent（↑↓ 选择，Enter 确认）
        </div>
        <button
          v-for="(prof, idx) in filteredProfiles"
          :key="prof.slug"
          :data-mention-idx="idx"
          type="button"
          class="my-menu-item"
          role="option"
          tabindex="-1"
          :id="`${menuId}-${idx}`"
          :aria-selected="idx === activeIndex"
          :class="{ 'my-accent-active': idx === activeIndex }"
          @mouseenter="activeIndex = idx"
          @mousedown.prevent="selectProfile(prof)"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-1.5">
              <Bot class="w-3.5 h-3.5 text-violet-300 shrink-0" />
              <span class="text-xs font-semibold truncate">{{ prof.name }}</span>
              <span class="text-[10px] font-mono text-zinc-400">@{{ prof.slug }}</span>
            </div>
            <div class="text-[10px] text-zinc-400 truncate pl-5 mt-0.5">
              {{ prof.cli_type }} · {{ prof.model || '默认模型' }} · {{ prof.reasoning_effort || '默认强度' }}
            </div>
          </div>
        </button>
      </div>
    </Teleport>

    <!-- 待发送附件/图片预览条 -->
    <div
      v-if="(attachments && attachments.length > 0) || uploading"
      class="px-3 pb-2.5 pt-1 flex flex-wrap items-center gap-2 border-t border-white/6"
    >
      <div
        v-for="att in attachments"
        :key="att.id"
        class="group relative flex items-center gap-2 rounded-lg bg-white/6 border border-white/10 px-2 py-1.5 max-w-[220px]"
      >
        <img
          v-if="att.is_image"
          :src="att.url"
          :alt="att.filename"
          class="w-8 h-8 rounded object-cover shrink-0 bg-black/40"
        />
        <Paperclip v-else class="w-3.5 h-3.5 text-sky-300 shrink-0" />
        <div class="min-w-0 flex-1">
          <div class="text-[11px] text-zinc-200 truncate" :title="att.filename">{{ att.filename }}</div>
          <div class="text-[10px] text-zinc-500 font-mono">{{ formatSize(att.size_bytes) }}</div>
        </div>
        <button
          type="button"
          class="p-0.5 rounded hover:bg-rose-500/25 text-zinc-400 hover:text-rose-200 transition-colors cursor-pointer"
          @click="emit('remove-attachment', att.id)"
        >
          <X class="w-3 h-3" />
        </button>
      </div>

      <div v-if="uploading" class="inline-flex items-center gap-1.5 text-xs text-sky-300 px-2 py-1">
        <Loader2 class="w-3.5 h-3.5 animate-spin" />
        <span>正在上传附件...</span>
      </div>
    </div>

    <!-- 底部轻工具栏 -->
    <div class="flex flex-wrap items-center justify-between gap-2 px-2.5 py-1.5 border-t border-[var(--my-canvas-border)] rounded-b-xl">
      <div class="flex items-center gap-1.5">
        <input
          ref="fileInputRef"
          type="file"
          multiple
          class="hidden"
          @change="onFilePick"
        />
        <MyButton
          variant="ghost" size="xs"
          :disabled="disabled || uploading"
          @click="fileInputRef?.click()"
        >
          <Paperclip class="w-3.5 h-3.5 text-sky-400" />
          <span>图片 / 附件</span>
        </MyButton>
        <MyButton
          variant="ghost" size="xs" class="!text-violet-300 hover:!bg-violet-500/15"
          :disabled="disabled || enabledProfiles.length === 0"
          @mousedown.prevent="triggerAtInsert"
        >
          <AtSign class="w-3.5 h-3.5 text-violet-400" />
          <span>提及 Agent</span>
        </MyButton>
      </div>
      <span class="text-[10px] text-zinc-500 hidden sm:inline">
        输入 @ 选择 Agent · 支持粘贴截图或拖拽文件
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
import { computed, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import { AtSign, Bot, Loader2, Paperclip, X } from 'lucide-vue-next'
import type { components } from '@/api/generated/schema'

type AgentProfile = components['schemas']['AgentProfile']
type AgentAttachment = components['schemas']['AgentAttachment']

const props = withDefaults(
  defineProps<{
    modelValue: string
    profiles: AgentProfile[]
    placeholder?: string
    minHeightClass?: string
    disabled?: boolean
    attachments?: AgentAttachment[]
    uploading?: boolean
  }>(),
  {
    placeholder: '',
    minHeightClass: 'min-h-[88px]',
    disabled: false,
    uploading: false,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'submit'): void
  (e: 'upload-files', files: File[]): void
  (e: 'remove-attachment', id: number): void
}>()

const menuId = useId()
const wrapperRef = ref<HTMLElement | null>(null)
const editorRef = ref<HTMLElement | null>(null)
const menuRef = ref<HTMLElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const menuStyle = ref<Record<string, string>>({})

const isComposing = ref(false)
const dragging = ref(false)
const menuOpen = ref(false)
const mentionQuery = ref('')
const activeIndex = ref(0)
let lastSerialized = ''

// Keep the active @query range so clicking an item reliably replaces it.
let activeMentionNode: Text | null = null
let activeMentionStart = 0
let activeMentionEnd = 0

const enabledProfiles = computed(() => (props.profiles ?? []).filter((p) => p.enabled))

const filteredProfiles = computed(() => {
  const q = mentionQuery.value.trim().toLowerCase()
  if (!q) return enabledProfiles.value
  return enabledProfiles.value.filter(
    (p) =>
      p.slug.toLowerCase().includes(q) ||
      p.name.toLowerCase().includes(q) ||
      p.cli_type.toLowerCase().includes(q) ||
      (p.model ?? '').toLowerCase().includes(q),
  )
})

const isEmpty = computed(() => props.modelValue.trim().length === 0)

function createMentionPillEl(slug: string): HTMLSpanElement {
  const prof = props.profiles.find((p) => p.slug === slug)
  const label = prof?.name || slug
  const span = document.createElement('span')
  span.contentEditable = 'false'
  span.dataset.agentSlug = slug
  span.className =
    'inline-flex items-center gap-0.5 px-1.5 py-0.5 mx-0.5 rounded-md bg-violet-500/25 text-violet-200 ring-1 ring-violet-400/45 font-medium text-[0.92em] select-none align-baseline'
  span.textContent = `@${label}`
  return span
}

function serializeNode(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) {
    return (node.textContent ?? '').replace(/\u00A0/g, ' ')
  }
  if (node.nodeType !== Node.ELEMENT_NODE) {
    return ''
  }
  const el = node as HTMLElement
  if (el.dataset.agentSlug) {
    return `@{agent:${el.dataset.agentSlug}}`
  }
  if (el.tagName === 'BR') {
    return '\n'
  }
  let acc = ''
  const isBlock = el.tagName === 'DIV' || el.tagName === 'P'
  for (const child of Array.from(el.childNodes)) {
    acc += serializeNode(child)
  }
  if (isBlock && el.previousSibling && !acc.startsWith('\n')) {
    return '\n' + acc
  }
  return acc
}

function serializeDOM(): string {
  const el = editorRef.value
  if (!el) return ''
  let out = ''
  for (const child of Array.from(el.childNodes)) {
    out += serializeNode(child)
  }
  return out.replace(/\n$/, '')
}

function renderValueToDOM(val: string) {
  const el = editorRef.value
  if (!el) return
  el.innerHTML = ''
  if (!val) {
    lastSerialized = ''
    return
  }
  const tokenRe = /@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}/g
  let last = 0
  let match: RegExpExecArray | null
  while ((match = tokenRe.exec(val)) !== null) {
    if (match.index > last) {
      el.appendChild(document.createTextNode(val.slice(last, match.index)))
    }
    const slug = match[1]
    if (slug) {
      el.appendChild(createMentionPillEl(slug))
    }
    last = match.index + match[0].length
  }
  if (last < val.length) {
    el.appendChild(document.createTextNode(val.slice(last)))
  }
  lastSerialized = val
}

function syncFromDOM() {
  const serialized = serializeDOM()
  lastSerialized = serialized
  emit('update:modelValue', serialized)
}

function onInput() {
  if (isComposing.value) return
  syncFromDOM()
  updateMentionQuery()
}

function onCompositionEnd() {
  isComposing.value = false
  syncFromDOM()
  updateMentionQuery()
}

function updateMentionQuery() {
  if (isComposing.value || props.disabled) return
  const sel = window.getSelection()
  const el = editorRef.value
  if (!sel || !el || sel.rangeCount === 0 || !sel.isCollapsed) {
    menuOpen.value = false
    return
  }
  const range = sel.getRangeAt(0)
  if (!el.contains(range.startContainer) || range.startContainer.nodeType !== Node.TEXT_NODE) {
    menuOpen.value = false
    return
  }
  const textNode = range.startContainer as Text
  const before = (textNode.textContent ?? '').slice(0, range.startOffset)
  const m = before.match(/(?:^|[\s\u00A0,，。(（])@([a-zA-Z0-9_-]*)$/)
  if (!m) {
    menuOpen.value = false
    activeMentionNode = null
    return
  }
  const query = m[1] ?? ''
  const atOffset = range.startOffset - query.length - 1
  const queryChanged = !menuOpen.value || query !== mentionQuery.value
  activeMentionNode = textNode
  activeMentionStart = atOffset
  activeMentionEnd = range.startOffset
  mentionQuery.value = query
  menuOpen.value = enabledProfiles.value.length > 0
  if (queryChanged) {
    activeIndex.value = 0
  } else if (activeIndex.value >= filteredProfiles.value.length) {
    activeIndex.value = Math.max(0, filteredProfiles.value.length - 1)
  }
}

function onKeyup(e: KeyboardEvent) {
  if (
    e.key === 'ArrowDown' ||
    e.key === 'ArrowUp' ||
    e.key === 'Enter' ||
    e.key === 'Tab' ||
    e.key === 'Escape'
  ) {
    return
  }
  updateMentionQuery()
}

function updateMenuPosition() {
  const el = wrapperRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const menuWidth = Math.min(288, Math.max(200, window.innerWidth - 24))
  const left = Math.max(12, Math.min(rect.left + 12, window.innerWidth - menuWidth - 12))
  const spaceAbove = rect.top
  const spaceBelow = window.innerHeight - rect.bottom
  if (spaceAbove >= 160 || spaceAbove >= spaceBelow) {
    menuStyle.value = {
      left: `${Math.round(left)}px`,
      bottom: `${Math.round(window.innerHeight - rect.top + 6)}px`,
    }
  } else {
    menuStyle.value = {
      left: `${Math.round(left)}px`,
      top: `${Math.round(rect.bottom + 6)}px`,
    }
  }
}

function scrollActiveOptionIntoView() {
  const el = menuRef.value?.querySelector(`[data-mention-idx="${activeIndex.value}"]`)
  if (el instanceof HTMLElement) {
    el.scrollIntoView({ block: 'nearest' })
  }
}

function selectProfile(prof: AgentProfile) {
  const el = editorRef.value
  if (!el) return
  el.focus()

  const pill = createMentionPillEl(prof.slug)
  const space = document.createTextNode('\u00A0')

  const sel = window.getSelection()
  if (activeMentionNode && el.contains(activeMentionNode)) {
    const r = document.createRange()
    r.setStart(activeMentionNode, activeMentionStart)
    r.setEnd(activeMentionNode, activeMentionEnd)
    r.deleteContents()
    r.insertNode(space)
    r.insertNode(pill)
    const after = document.createRange()
    after.setStart(space, space.length)
    after.collapse(true)
    sel?.removeAllRanges()
    sel?.addRange(after)
  } else {
    el.appendChild(pill)
    el.appendChild(space)
    const after = document.createRange()
    after.setStart(space, space.length)
    after.collapse(true)
    sel?.removeAllRanges()
    sel?.addRange(after)
  }

  menuOpen.value = false
  activeMentionNode = null
  mentionQuery.value = ''
  syncFromDOM()
}

function triggerAtInsert() {
  const el = editorRef.value
  if (!el || props.disabled) return
  el.focus()
  const sel = window.getSelection()
  let range: Range
  if (sel && sel.rangeCount > 0 && el.contains(sel.getRangeAt(0).startContainer)) {
    range = sel.getRangeAt(0).cloneRange()
  } else {
    range = document.createRange()
    range.selectNodeContents(el)
    range.collapse(false)
  }
  const node = document.createTextNode('@')
  range.deleteContents()
  range.insertNode(node)
  const after = document.createRange()
  after.setStart(node, 1)
  after.collapse(true)
  sel?.removeAllRanges()
  sel?.addRange(after)
  syncFromDOM()
  updateMentionQuery()
}

const showSuggestions = computed(() => menuOpen.value && filteredProfiles.value.length > 0)

function onKeydown(e: KeyboardEvent) {
  if (e.isComposing || isComposing.value) return
  if (showSuggestions.value) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      activeIndex.value = (activeIndex.value + 1) % filteredProfiles.value.length
      scrollActiveOptionIntoView()
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      activeIndex.value =
        (activeIndex.value - 1 + filteredProfiles.value.length) % filteredProfiles.value.length
      scrollActiveOptionIntoView()
      return
    }
    if (e.key === 'Enter' || e.key === 'Tab') {
      e.preventDefault()
      const chosen = filteredProfiles.value[activeIndex.value]
      if (chosen) selectProfile(chosen)
      return
    }
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      menuOpen.value = false
      return
    }
  }

  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    emit('submit')
  }
}

function onPaste(e: ClipboardEvent) {
  const files = Array.from(e.clipboardData?.files ?? [])
  if (files.length > 0) {
    e.preventDefault()
    emit('upload-files', files)
    return
  }
  const plain = e.clipboardData?.getData('text/plain')
  if (plain !== undefined) {
    e.preventDefault()
    const sel = window.getSelection()
    if (!sel || sel.rangeCount === 0) return
    const range = sel.getRangeAt(0)
    range.deleteContents()
    const textNode = document.createTextNode(plain)
    range.insertNode(textNode)
    const after = document.createRange()
    after.setStart(textNode, textNode.length)
    after.collapse(true)
    sel.removeAllRanges()
    sel.addRange(after)
    syncFromDOM()
  }
}

function onBlur() {
  setTimeout(() => {
    menuOpen.value = false
  }, 150)
}

function onFilePick(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  if (files.length > 0) {
    emit('upload-files', files)
  }
  input.value = ''
}

function onDragLeave(e: DragEvent) {
  if (!wrapperRef.value?.contains(e.relatedTarget as Node | null)) {
    dragging.value = false
  }
}

function onDrop(e: DragEvent) {
  dragging.value = false
  if (props.disabled) return
  const files = Array.from(e.dataTransfer?.files ?? [])
  if (files.length > 0) {
    emit('upload-files', files)
  }
}

function formatSize(bytes?: number) {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

watch(
  () => props.modelValue,
  (next) => {
    if (next !== lastSerialized) {
      renderValueToDOM(next)
    }
  },
)

watch(menuOpen, (open) => {
  if (open) {
    updateMenuPosition()
    window.addEventListener('resize', updateMenuPosition, { passive: true })
    window.addEventListener('scroll', updateMenuPosition, { passive: true, capture: true })
  } else {
    window.removeEventListener('resize', updateMenuPosition)
    window.removeEventListener('scroll', updateMenuPosition, true)
  }
})

onMounted(() => {
  renderValueToDOM(props.modelValue)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateMenuPosition)
  window.removeEventListener('scroll', updateMenuPosition, true)
})
</script>
