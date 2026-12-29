<template>
  <div
    class="my-prose agent-md min-w-0 leading-relaxed wrap-anywhere"
    @click="onContainerClick"
    v-html="renderedHtml"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Marked, type RendererObject } from 'marked'
import type { components } from '@/api/generated/schema'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

type AgentProfile = components['schemas']['AgentProfile']

const props = defineProps<{
  text: string
  profiles?: AgentProfile[]
  workDir?: string
}>()

const emit = defineEmits<{
  (e: 'open-file', payload: { path: string; label: string }): void
}>()

const toast = useToastStore()

function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function isSafeExternalHref(raw: string): boolean {
  const trimmed = raw.trim()
  if (trimmed.startsWith('#')) return true
  try {
    const u = new URL(trimmed)
    return u.protocol === 'http:' || u.protocol === 'https:' || u.protocol === 'mailto:'
  } catch {
    return false
  }
}

function resolveWorkspaceFilePath(rawHref: string, workDir?: string): string | null {
  let href = rawHref.trim()
  if (!href || href.startsWith('#')) return null
  // Reject dangerous schemes immediately.
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(href)) {
    if (href.toLowerCase().startsWith('file://')) {
      href = href.slice('file://'.length)
      if (/^\/[A-Za-z]:/.test(href)) {
        href = href.slice(1)
      }
    } else {
      return null
    }
  }
  // Strip line anchors (#L10-L20) and query strings.
  href = href.split('#')[0]?.split('?')[0] ?? ''
  if (!href) return null
  try {
    href = decodeURIComponent(href)
  } catch {
    // keep raw if malformed percent-encoding
  }

  // Absolute filesystem path
  if (href.startsWith('/') || /^[A-Za-z]:[\\/]/.test(href)) {
    return normalizePosixOrWinPath(href)
  }

  // Relative workspace file path (e.g. ./plan.md, docs/spec.md, ../README.md)
  const base = (workDir || '').trim()
  if (!base) return null
  const joined = base.replace(/[\\/]+$/, '') + '/' + href.replace(/^\.[\\/]/, '')
  return normalizePosixOrWinPath(joined)
}

function normalizePosixOrWinPath(p: string): string {
  const isWin = /^[A-Za-z]:/.test(p)
  const slash = p.replace(/\\/g, '/')
  const leadingSlash = slash.startsWith('/')
  const parts = slash.split('/')
  const stack: string[] = []
  for (const part of parts) {
    if (!part || part === '.') continue
    if (part === '..') {
      if (stack.length > (isWin ? 1 : 0)) stack.pop()
      continue
    }
    stack.push(part)
  }
  return (leadingSlash ? '/' : '') + stack.join('/')
}

const profileMap = computed(() => {
  const m = new Map<string, AgentProfile>()
  for (const p of props.profiles ?? []) {
    m.set(p.slug, p)
  }
  return m
})

const tokenRe = /@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}/g

const renderedHtml = computed(() => {
  const raw = props.text || ''
  if (!raw) return ''
  const currentWorkDir = props.workDir

  const renderer: RendererObject = {
    html({ text }) {
      return escapeHtml(text)
    },
    code({ text, lang }) {
      const cleanLang = escapeHtml((lang || '').trim().split(/\s+/)[0] || 'text')
      const encoded = encodeURIComponent(text)
      return `<div class="my-code-block keep-light-text my-2.5">
  <div class="my-code-block-head font-mono">
    <span class="truncate">${cleanLang}</span>
    <button type="button" class="agent-copy-code-btn my-btn shrink-0 text-zinc-200 hover:text-white hover:bg-white/16" data-variant="ghost" data-size="xs" data-code="${encoded}">复制</button>
  </div>
  <pre class="my-code-block-pre m-0 rounded-none border-0"><code>${escapeHtml(text)}</code></pre>
</div>`
    },
    codespan({ text }) {
      return `<code class="agent-inline-code">${escapeHtml(text)}</code>`
    },
    link({ href, title, tokens }) {
      const label = this.parser.parseInline(tokens)
      const rawHref = (href || '').trim()
      if (isSafeExternalHref(rawHref)) {
        const safeHref = escapeHtml(rawHref)
        const titleAttr = title ? ` title="${escapeHtml(title)}"` : ''
        return `<a href="${safeHref}"${titleAttr} target="_blank" rel="noopener noreferrer" class="text-info hover:text-fg underline underline-offset-2">${label}</a>`
      }
      const localPath = resolveWorkspaceFilePath(rawHref, currentWorkDir)
      if (localPath) {
        const encodedPath = encodeURIComponent(localPath)
        const plainLabel = escapeHtml(tokens.map((tk) => ('raw' in tk ? tk.raw : '')).join('') || localPath)
        return `<button type="button" class="agent-file-link inline-flex items-center gap-1 px-1.5 py-0.5 mx-0.5 rounded-md bg-(--my-info-bg) hover:bg-(--my-ctrl-bg-hover) text-info ring-1 ring-(--my-info-border) max-w-full text-[0.92em] align-baseline transition-colors cursor-pointer" data-file-path="${encodedPath}" data-file-label="${plainLabel}" title="${escapeHtml(localPath)}">📄 ${label}</button>`
      }
      return label
    },
    table(token) {
      const headerCells = token.header
        .map((cell) => {
          const align = cell.align ? ` style="text-align:${cell.align}"` : ''
          return `<th${align}>${this.parser.parseInline(cell.tokens)}</th>`
        })
        .join('')
      const bodyRows = token.rows
        .map(
          (row) =>
            `<tr>${row
              .map((cell) => {
                const align = cell.align ? ` style="text-align:${cell.align}"` : ''
                return `<td${align}>${this.parser.parseInline(cell.tokens)}</td>`
              })
              .join('')}</tr>`,
        )
        .join('')
      return `<div class="my-table-wrap my-2.5"><table class="my-table"><thead><tr>${headerCells}</tr></thead><tbody>${bodyRows}</tbody></table></div>`
    },
  }

  const md = new Marked({ gfm: true, breaks: true, renderer })
  let html = md.parse(raw, { async: false }) as string
  html = html.replace(tokenRe, (_full, slug: string) => {
    const prof = profileMap.value.get(slug)
    const label = escapeHtml(prof?.name || slug)
    const metaParts = [
      `@${slug}`,
      prof?.cli_type,
      prof?.model || '默认模型',
      prof?.reasoning_effort || '默认思考强度',
    ].filter(Boolean)
    const tip = escapeHtml(metaParts.join(' · '))
    return `<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 mx-0.5 rounded-md bg-(--my-accent-soft-bg) text-(--my-accent-soft-text) ring-1 ring-(--my-accent-soft-border) max-w-full font-medium text-[0.92em] align-baseline" title="${tip}"><span>@</span><span>${label}</span></span>`
  })
  return html
})

async function onContainerClick(ev: MouseEvent) {
  const target = ev.target as HTMLElement | null

  const fileBtn = target?.closest('.agent-file-link') as HTMLButtonElement | null
  if (fileBtn) {
    const encodedPath = fileBtn.dataset.filePath
    if (encodedPath) {
      try {
        const path = decodeURIComponent(encodedPath)
        const label = fileBtn.dataset.fileLabel || path.split('/').pop() || path
        emit('open-file', { path, label })
      } catch {
        // ignore malformed encoding
      }
    }
    return
  }

  const btn = target?.closest('.agent-copy-code-btn') as HTMLButtonElement | null
  if (!btn) return
  const encoded = btn.dataset.code
  if (!encoded) return
  try {
    const decoded = decodeURIComponent(encoded)
    const ok = await copyToClipboard(decoded)
    if (ok) {
      const prev = btn.textContent
      btn.textContent = '已复制'
      toast.success('已复制代码')
      setTimeout(() => {
        btn.textContent = prev || '复制'
      }, 1500)
    }
  } catch {
    toast.error('复制失败')
  }
}
</script>

<style>
/* Keep conversation text compact and at full contrast, including nested lists. */
.agent-md :is(p, ul, ol) {
  margin-block: 0.45rem;
  color: inherit;
}
.agent-md :is(li, blockquote) > p {
  margin-block: 0;
}
.agent-md > :first-child { margin-top: 0; }
.agent-md > :last-child { margin-bottom: 0; }
/* Tailwind Preflight clears list markers in the installed Core 0.3.3. */
.agent-md ul { list-style-type: disc; }
.agent-md ol { list-style-type: decimal; }
</style>
