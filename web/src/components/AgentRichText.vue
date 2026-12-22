<template>
  <div
    class="agent-md text-sm leading-relaxed break-words"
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

function isSafeHref(raw: string | null | undefined): boolean {
  if (!raw) return false
  const trimmed = raw.trim()
  if (trimmed.startsWith('/') || trimmed.startsWith('#')) return true
  try {
    const u = new URL(trimmed)
    return u.protocol === 'http:' || u.protocol === 'https:' || u.protocol === 'mailto:'
  } catch {
    return false
  }
}

const renderer: RendererObject = {
  // Never pass raw untrusted HTML through from markdown source.
  html({ text }) {
    return escapeHtml(text)
  },
  code({ text, lang }) {
    const cleanLang = escapeHtml((lang || '').trim().split(/\s+/)[0] || 'text')
    const encoded = encodeURIComponent(text)
    return `<div class="agent-code-block keep-light-text my-2.5 rounded-xl overflow-hidden border border-white/10 bg-[#0b0e17]">
  <div class="flex items-center justify-between px-3 py-1.5 bg-white/5 border-b border-white/8 text-[11px] font-mono text-zinc-400">
    <span>${cleanLang}</span>
    <button type="button" class="agent-copy-code-btn inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-white/8 hover:bg-white/16 text-zinc-200 transition-colors cursor-pointer" data-code="${encoded}">复制</button>
  </div>
  <pre class="p-3 overflow-x-auto text-xs font-mono text-zinc-100 leading-relaxed m-0"><code>${escapeHtml(text)}</code></pre>
</div>`
  },
  codespan({ text }) {
    return `<code class="agent-inline-code">${escapeHtml(text)}</code>`
  },
  link({ href, title, tokens }) {
    const label = this.parser.parseInline(tokens)
    if (!isSafeHref(href)) {
      return label
    }
    const safeHref = escapeHtml(href)
    const titleAttr = title ? ` title="${escapeHtml(title)}"` : ''
    return `<a href="${safeHref}"${titleAttr} target="_blank" rel="noopener noreferrer" class="text-sky-300 hover:text-sky-200 underline underline-offset-2">${label}</a>`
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
    return `<div class="agent-table-wrap my-2.5 overflow-x-auto rounded-xl border border-white/10"><table><thead><tr>${headerCells}</tr></thead><tbody>${bodyRows}</tbody></table></div>`
  },
}

const md = new Marked({
  gfm: true,
  breaks: true,
  renderer,
})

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
  let html = md.parse(raw, { async: false }) as string
  // Replace structured @{agent:<slug>} tokens with styled violet pills.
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
    return `<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 mx-0.5 rounded-md bg-violet-500/25 text-violet-200 ring-1 ring-violet-400/40 font-medium text-[0.92em] align-baseline" title="${tip}"><span class="text-violet-300">@</span><span>${label}</span></span>`
  })
  return html
})

async function onContainerClick(ev: MouseEvent) {
  const target = ev.target as HTMLElement | null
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
