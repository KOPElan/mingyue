<template>
  <div class="note-body flex flex-1 flex-col" :class="{ 'is-empty': empty, 'is-dragging': dragging }"
    @dragover.prevent="dragging = true" @dragleave="dragging = false" @drop.prevent.stop="drop">
    <div ref="host" class="flex flex-col flex-1" />
    <input ref="picker" type="file" hidden multiple :aria-label="t('notes.attach')" @change="choose" />
    <ServerFilePicker v-if="pickingReference" :excluded="referencePaths" :limit="serverFileLimit - referencePaths.length"
      :hint="t('files.referenceHint')" @select="addReferences" @close="pickingReference = false" />
  </div>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, ref, render, watch } from 'vue'
import { EditorView, type NodeViewConstructor } from 'prosemirror-view'
import 'prosemirror-view/style/prosemirror.css'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import type { FileEntry } from '@/api/client'
import { serverFileLimit, type FileReference } from '@/utils/serverFiles'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import ServerFilePicker from '@/components/ServerFilePicker.vue'
import {
  createEditorState, insertFiles, isChecklist, pasteText, toBlocks, toggleChecklist,
  type Block, type NoteFile,
} from './editor'
import NoteAttachment from './NoteAttachment.vue'

const props = defineProps<{ blocks: Block[]; files: NoteFile[]; referenceUrls: Map<string, string> }>()
const emit = defineEmits<{ edit: [blocks: Block[], files: NoteFile[]]; uploading: [value: boolean] }>()
const { t, locale } = useI18n()
const toast = useToastStore()
const host = ref<HTMLElement>()
const picker = ref<HTMLInputElement>()
const pickingReference = ref(false)
const referencePaths = computed(() => props.blocks.flatMap(b => b.reference ? [b.reference.path] : []))
const checklist = ref(false)
const empty = ref(false)
const dragging = ref(false)
const attachments = new Map(props.files.map(f => [f.id, f]))
const cancel = new AbortController()
let view: EditorView
let uploadPos: number | null = null

// Keep the checkbox outside the editable text. Browsers must not merge it into a line during IME input.
const paragraph: NodeViewConstructor = (node, editor, getPos) => {
  const dom = document.createElement('p')
  if (node.attrs.check == null) return { dom, contentDOM: dom }
  const contentDOM = document.createElement('span')
  const tick = document.createElement('button')
  dom.className = 'note-check'
  tick.contentEditable = 'false'
  tick.type = 'button'
  tick.setAttribute('role', 'checkbox')
  tick.setAttribute('aria-checked', String(node.attrs.check))
  tick.setAttribute('aria-label', t('notes.check'))
  tick.onmousedown = event => event.preventDefault()
  tick.onclick = () => {
    const pos = getPos()
    if (pos === undefined) return
    const keyboard = document.activeElement === tick
    editor.dispatch(editor.state.tr.setNodeMarkup(pos, undefined, { check: !node.attrs.check }))
    if (keyboard) (editor.nodeDOM(pos) as HTMLElement)?.querySelector('button')?.focus()
  }
  dom.append(tick, contentDOM)
  return { dom, contentDOM, stopEvent: event => event.target === tick }
}

// Keep metadata through undo/redo, including while an attachment is absent from the document.
const file: NodeViewConstructor = (node, editor, getPos) => {
  const dom = document.createElement('div')
  dom.contentEditable = 'false'
  const onRemove = () => {
    const pos = getPos()
    if (pos === undefined) return
    editor.dispatch(editor.state.tr.delete(pos, pos + node.nodeSize))
    editor.focus()
  }
  const reference: FileReference | null = node.attrs.reference
  let stop: (() => void) | undefined
  if (reference) {
    dom.className = 'my-2'
    stop = watch(() => props.referenceUrls.get(reference.path), url => {
      render(h(FileReferenceCard, {
        name: reference.name, path: reference.path, size: reference.size, url, removable: true, onRemove,
      }), dom)
    }, { immediate: true })
  } else {
    const item = attachments.get(node.attrs.id)
    if (item) render(h(NoteAttachment, { file: item, onRemove }), dom)
  }
  return { dom, destroy() { stop?.(); render(null, dom) }, stopEvent: () => true, ignoreMutation: () => true }
}

function attributes() {
  return {
    role: 'textbox', 'aria-multiline': 'true', 'aria-label': t('notes.body'),
    'data-placeholder': t('notes.placeholder'),
  }
}

function syncSelection() {
  const { doc } = view.state
  checklist.value = isChecklist(view.state)
  empty.value = doc.childCount === 1 && doc.firstChild?.type.name === 'paragraph'
    && doc.firstChild.attrs.check == null && doc.firstChild.content.size === 0
}

onMounted(() => {
  view = new EditorView(host.value!, {
    state: createEditorState(props.blocks),
    attributes: attributes(),
    scrollThreshold: { top: 0, bottom: 88, left: 0, right: 0 },
    scrollMargin: { top: 0, bottom: 96, left: 0, right: 0 },
    nodeViews: { paragraph, file },
    dispatchTransaction(tr) {
      if (uploadPos !== null) uploadPos = tr.mapping.map(uploadPos)
      view.updateState(view.state.apply(tr))
      syncSelection()
      if (tr.docChanged) {
        const blocks = toBlocks(view.state.doc)
        const files = blocks.flatMap(b => b.file_id ? [attachments.get(b.file_id)!] : [])
        emit('edit', blocks, files)
      }
    },
    handleDOMEvents: {
      paste(_, event) {
        const data = event.clipboardData
        if (!data) return false
        event.preventDefault()
        if (data.files.length) void upload(Array.from(data.files))
        else if (data.getData('text/plain')) view.dispatch(pasteText(view.state, data.getData('text/plain')))
        return true
      },
      // The enclosing element handles uploads, including drops just outside the text.
      drop(_, event) {
        if (!event.dataTransfer?.files.length) return false
        event.preventDefault()
        return true
      },
    },
  })
  syncSelection()
})

watch(locale, () => {
  view.setProps({ attributes: attributes() })
  view.dom.querySelectorAll('.note-check button').forEach(el => el.setAttribute('aria-label', t('notes.check')))
})

async function upload(files: File[], pos = view.state.selection.from) {
  if (!files.length || uploadPos !== null) return
  if (files.length + props.files.length > 64) return toast.error(t('notes.fileCount'))
  if (files.some(f => f.size === 0 || f.size > 20 * 1024 * 1024)) return toast.error(t('notes.fileSize'))
  uploadPos = pos
  emit('uploading', true)
  const ids: number[] = []
  try {
    for (const f of files) {
      const body = new FormData()
      body.append('file', f)
      const response = await fetch('/api/v1/notes/files', { method: 'POST', body, signal: cancel.signal })
      if (!response.ok) throw new Error()
      const info: NoteFile = await response.json()
      attachments.set(info.id, info)
      ids.push(info.id)
    }
    view.dispatch(insertFiles(view.state, uploadPos, ids))
    view.focus()
  } catch {
    if (!cancel.signal.aborted) toast.error(t('notes.uploadFailed'))
  } finally {
    uploadPos = null
    emit('uploading', false)
  }
}

function drop(event: DragEvent) {
  dragging.value = false
  if (!event.dataTransfer?.files.length) return
  const target = view.posAtCoords({ left: event.clientX, top: event.clientY })
  void upload(Array.from(event.dataTransfer.files), target?.pos)
}

function choose() {
  const el = picker.value!
  if (el.files) void upload(Array.from(el.files))
  el.value = ''
}

function reference() {
  if (referencePaths.value.length >= serverFileLimit) return toast.error(t('files.referenceLimit'))
  pickingReference.value = true
}

function addReferences(files: FileEntry[]) {
  pickingReference.value = false
  if (!files.length || view.isDestroyed) return
  const refs = files.map(({ path, name, size }) => ({ path, name, size }))
  view.dispatch(insertFiles(view.state, view.state.selection.from, refs))
  view.focus()
}

function checkLine(index: number) {
  const { doc, tr } = view.state
  doc.forEach((line, pos, i) => {
    if (i === index && line.attrs.check != null) {
      tr.setNodeMarkup(pos, undefined, { check: !line.attrs.check })
    }
  })
  if (tr.docChanged) view.dispatch(tr)
}

function toggle() {
  toggleChecklist(view.state, view.dispatch)
  view.focus()
}

onBeforeUnmount(() => {
  cancel.abort()
  view.destroy()
})

// The title receives focus on creation. Support pasting a screenshot or a multiline note immediately.
function pasteFromTitle(event: ClipboardEvent) {
  const data = event.clipboardData
  if (!data) return
  if (data.files.length) {
    event.preventDefault()
    void upload(Array.from(data.files))
  } else if (empty.value && !(event.target as HTMLInputElement).value && /[\r\n]/.test(data.getData('text/plain'))) {
    event.preventDefault()
    view.dispatch(pasteText(view.state, data.getData('text/plain')))
    view.focus()
  }
}

defineExpose({ checklist, toggle, checkLine, drop, pasteFromTitle, reference, focus: () => view.focus(), attach: () => picker.value?.click() })
</script>

<style scoped>
.note-body { min-height: 10rem; }
.note-body.is-dragging { outline: 2px dashed var(--my-accent-top); border-radius: .625rem; }
.note-body :deep(.ProseMirror) {
  flex: 1;
  color: var(--my-fg);
  font-size: 1rem;
  line-height: 1.85;
  outline: none;
  overflow-wrap: anywhere;
  caret-color: var(--my-accent-top);
  padding-bottom: 4rem;
}
.note-body.is-empty :deep(.ProseMirror)::before {
  content: attr(data-placeholder);
  color: var(--my-fg-subtle);
  position: absolute;
  pointer-events: none;
}
.note-body :deep(p) { margin: 0 0 .25rem; min-height: 1.85em; }
.note-body :deep(.note-check) { position: relative; padding-left: 1.875rem; }
.note-body :deep(.note-check button) {
  position: absolute;
  left: -.25rem;
  top: .02rem;
  width: 1.75rem;
  height: 1.8rem;
  display: grid;
  place-items: center;
  cursor: pointer;
}
.note-body :deep(.note-check button)::before {
  content: '';
  height: 1.125rem;
  width: 1.125rem;
  border: 1.5px solid var(--my-fg-subtle);
  border-radius: 50%;
}
.note-body :deep(.note-check button[aria-checked=true])::before {
  background: var(--my-accent-top);
  border-color: var(--my-accent-top);
}
.note-body :deep(.note-check button[aria-checked=true])::after {
  content: '';
  position: absolute;
  width: .3rem;
  height: .59rem;
  transform: translateY(-.06rem) rotate(45deg);
  border: solid white;
  border-width: 0 2px 2px 0;
}
.note-body :deep(.note-check button[aria-checked=true] + span) {
  color: var(--my-fg-muted);
  text-decoration: line-through;
}
</style>
