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
          v-liquid-glass
          class="liquid-glass liquid-glass-popover rounded-2xl px-3 py-1.5 inline-flex items-center gap-2 max-w-[260px]"
        >
          <span
            v-if="state.icon"
            class="w-6 h-6 rounded-lg inline-flex items-center justify-center shrink-0"
            :class="state.iconWrapClass || 'bg-white/10'"
          >
            <component :is="state.icon" class="w-3.5 h-3.5" :class="state.iconClass" />
          </span>

          <div class="min-w-0 flex flex-col">
            <div class="flex items-center gap-1.5 min-w-0">
              <span class="text-xs font-semibold text-white truncate">{{ state.label }}</span>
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
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import type { SidebarHoverState } from '@/composables/useCollapsibleSidebar'

defineProps<{
  state: SidebarHoverState
}>()
</script>
