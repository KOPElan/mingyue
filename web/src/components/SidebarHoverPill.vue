<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-[opacity,transform] duration-150 ease-out"
      enter-from-class="opacity-0 -translate-x-1.5 scale-95"
      enter-to-class="opacity-100 translate-x-0 scale-100"
      leave-active-class="transition-[opacity,transform] duration-100 ease-in"
      leave-from-class="opacity-100 translate-x-0 scale-100"
      leave-to-class="opacity-0 -translate-x-1 scale-95"
    >
      <div
        v-if="state.visible && state.label"
        class="fixed z-[70] pointer-events-none -translate-y-1/2"
        :style="{ left: `${state.x}px`, top: `${state.y}px` }"
        role="tooltip"
      >
        <div
          v-my-glass
          class="my-popover my-tooltip"
          :data-rich="state.subtitle ? 'true' : undefined"
        >
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="text-xs font-semibold truncate">{{ state.label }}</span>
            <span
              v-if="state.badge !== '' && state.badge !== undefined && state.badge !== null"
              class="min-w-[18px] h-4 px-1 rounded-full inline-flex items-center justify-center text-[10px] font-mono font-medium tabular-nums shrink-0"
              :class="state.badgeClass || 'bg-white/12 text-zinc-200'"
            >
              {{ state.badge }}
            </span>
          </div>
          <span
            v-if="state.subtitle"
            class="text-[10px] text-zinc-400 truncate max-w-[196px]"
          >
            {{ state.subtitle }}
          </span>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { vMyGlass } from '@mingyue-ui/vue'
import type { SidebarHoverState } from '@/composables/useCollapsibleSidebar'

defineProps<{
  state: SidebarHoverState
}>()
</script>
