<template>
  <div class="fixed top-5 right-5 z-[70] flex flex-col gap-2.5 max-w-sm w-full pointer-events-none">
    <TransitionGroup
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0 translate-y-2 scale-95"
      enter-to-class="opacity-100 translate-y-0 scale-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 scale-95"
    >
      <div
        v-for="t in toast.items"
        :key="t.id"
        class="pointer-events-auto fluent-popover rounded-xl px-4 py-3 flex items-center gap-3 text-sm"
        :class="{
          'border-emerald-400/35': t.type === 'success',
          'border-rose-400/40': t.type === 'error',
          'border-sky-400/35': t.type === 'info',
        }"
      >
        <CheckCircle2 v-if="t.type === 'success'" class="w-4 h-4 text-emerald-400 shrink-0" />
        <AlertCircle v-else-if="t.type === 'error'" class="w-4 h-4 text-rose-400 shrink-0" />
        <Info v-else class="w-4 h-4 text-sky-400 shrink-0" />
        <span class="flex-1 text-zinc-100 leading-snug">{{ t.message }}</span>
        <button
          type="button"
          class="btn-ghost btn-icon-xs shrink-0"
          aria-label="关闭通知"
          @click="toast.remove(t.id)"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { AlertCircle, CheckCircle2, Info, X } from 'lucide-vue-next'
import { useToastStore } from '@/stores/toast'

const toast = useToastStore()
</script>
