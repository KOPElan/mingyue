<template>
  <div
    class="studio-shell flex flex-col md:flex-row flex-1 min-h-0 overflow-hidden"
    :class="flush ? 'studio-shell-flush h-full' : 'rounded-2xl md:h-full'"
  >
    <!-- 左侧一体化轻磨砂导航栏（移动端顶部横向紧凑栏，桌面端贴边独立滚动） -->
    <aside
      v-if="$slots.sidebar"
      class="studio-sidebar w-full shrink-0 border-b md:border-b-0 md:border-r p-3 md:h-full md:overflow-y-auto no-scrollbar"
      :class="sidebarWidthClass"
    >
      <slot name="sidebar" />
    </aside>

    <!-- 右侧纯实心静谧内容画布 -->
    <div class="studio-canvas flex-1 min-w-0 flex flex-col min-h-0 overflow-hidden">
      <div v-if="$slots.toolbar" class="studio-toolbar shrink-0 px-3.5 sm:px-4 py-2.5">
        <slot name="toolbar" />
      </div>

      <div v-if="$slots.subbar" class="shrink-0">
        <slot name="subbar" />
      </div>

      <div
        class="flex-1 min-h-0"
        :class="bodyFlex ? 'flex flex-col overflow-hidden relative' : 'overflow-y-auto'"
      >
        <slot />
      </div>

      <div
        v-if="$slots.footer"
        class="shrink-0 px-4 py-1.5 border-t studio-divider text-[11px] text-zinc-500 flex items-center justify-between gap-2"
      >
        <slot name="footer" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    flush?: boolean
    sidebarWidthClass?: string
    bodyFlex?: boolean
  }>(),
  {
    flush: false,
    sidebarWidthClass: 'md:w-[232px]',
    bodyFlex: false,
  },
)
</script>
