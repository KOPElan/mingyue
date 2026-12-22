<template>
  <span class="whitespace-pre-wrap break-words leading-relaxed">
    <template v-for="(seg, idx) in segments" :key="idx">
      <span
        v-if="seg.kind === 'mention'"
        class="inline-flex items-center gap-1 px-1.5 py-0.5 mx-0.5 rounded-md bg-violet-500/25 text-violet-200 ring-1 ring-violet-400/40 font-medium text-[0.92em] align-baseline"
        :title="seg.tooltip"
      >
        <span class="text-violet-300">@</span><span>{{ seg.label }}</span>
      </span>
      <template v-else>{{ seg.text }}</template>
    </template>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { components } from '@/api/generated/schema'

type AgentProfile = components['schemas']['AgentProfile']

const props = defineProps<{
  text: string
  profiles?: AgentProfile[]
}>()

const tokenRe = /@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}/g

const profileMap = computed(() => {
  const m = new Map<string, AgentProfile>()
  for (const p of props.profiles ?? []) {
    m.set(p.slug, p)
  }
  return m
})

const segments = computed(() => {
  const raw = props.text || ''
  const out: { kind: 'text' | 'mention'; text: string; label?: string; tooltip?: string }[] = []
  let last = 0
  let match: RegExpExecArray | null
  tokenRe.lastIndex = 0
  while ((match = tokenRe.exec(raw)) !== null) {
    if (match.index > last) {
      out.push({ kind: 'text', text: raw.slice(last, match.index) })
    }
    const slug = match[1] ?? ''
    const prof = profileMap.value.get(slug)
    const metaParts = [
      `@${slug}`,
      prof?.cli_type,
      prof?.model || '默认模型',
      prof?.reasoning_effort || '默认思考强度',
    ].filter(Boolean)
    out.push({
      kind: 'mention',
      text: match[0],
      label: prof?.name || slug,
      tooltip: metaParts.join(' · '),
    })
    last = match.index + match[0].length
  }
  if (last < raw.length) {
    out.push({ kind: 'text', text: raw.slice(last) })
  }
  return out
})
</script>
