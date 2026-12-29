<template>
  <div
    class="flex items-center justify-between gap-2 rounded-xl keep-light-text app-code-surface border border-white/10 px-3 py-2"
  >
    <code :class="compact ? 'text-xs' : 'text-xs sm:text-sm'" class="font-mono text-sky-300 text-left wrap-anywhere">
      {{ command }}
    </code>
    <MyButton
      variant="ghost" size="xs" class="shrink-0 keep-light-text !text-zinc-100 !border-white/15 hover:!bg-white/10"
      @click="copyCommand"
    >
      <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-400" />
      <Copy v-else class="w-3.5 h-3.5" />
      <span>{{ copied ? t('common.copied') : compact ? t('gate.copyCmd') : t('common.copy') }}</span>
    </MyButton>
  </div>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
import { onUnmounted, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()
const props = defineProps<{ command: string; compact?: boolean }>()
const toast = useToastStore()
const copied = ref(false)
let timer: number | undefined
onUnmounted(() => window.clearTimeout(timer))

async function copyCommand() {
  const cmd = props.command
  const ok = await copyToClipboard(cmd)
  if (ok) {
    copied.value = true
    window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      copied.value = false
    }, 1800)
    toast.success(t('common.copiedText', { text: cmd }))
  } else {
    toast.info(t('common.copyFailedManual', { text: cmd }))
  }
}
</script>
