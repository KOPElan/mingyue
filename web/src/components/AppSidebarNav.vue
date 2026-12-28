<template>
  <!-- MyNavList 的 item-extra 在 button 内。含独立操作的行使用同一套 core 导航样式。 -->
  <nav v-if="$slots.actions" class="my-nav-list app-sidebar-nav" :class="classes" :aria-label="label">
    <div class="my-nav-list-group">
      <div v-for="entry in items" :key="entry.id" class="group relative flex items-center min-w-0">
        <button
          type="button"
          class="my-nav-item min-w-0"
          :data-active="entry.id === selected"
          :aria-current="entry.id === selected ? 'page' : undefined"
          :aria-label="entry.label"
          @mouseenter="emit('hover', $event, entry)"
          @focus="emit('hover', $event, entry)"
          @mouseleave="emit('leave')"
          @blur="emit('leave')"
          @click="select(entry.id)"
        >
          <span class="inline-flex items-center gap-2 min-w-0 flex-1">
            <span class="inline-flex items-center justify-center shrink-0" :class="entry.detail ? ['size-7 rounded-lg', entry.iconWrapClass] : ''">
              <component :is="entry.icon" class="size-3.5" :class="entry.iconClass" />
            </span>
            <span class="nav-text min-w-0 flex-1">
              <span class="block truncate">{{ entry.label }}</span>
              <span v-if="entry.detail" class="block truncate text-[10px] font-mono text-zinc-500" :title="entry.subtitle">
                {{ entry.subtitle }}
              </span>
            </span>
          </span>
          <span v-if="entry.running" class="size-2 shrink-0 rounded-full bg-violet-400 animate-pulse" :title="entry.running" />
          <span v-if="entry.badge !== undefined" class="nav-text text-[11px] font-mono text-zinc-400">{{ entry.badge }}</span>
        </button>
        <div class="nav-actions flex items-center shrink-0">
          <slot name="actions" :item="entry" />
        </div>
      </div>
    </div>
  </nav>

  <MyNavList
    v-else
    class="app-sidebar-nav"
    :class="classes"
    :items="items"
    :aria-label="label"
    :model-value="selected"
    :accent="false"
    @update:model-value="select"
    @mouseenter.capture="hover"
    @focus.capture="hover"
    @mouseleave.capture="leave"
    @blur.capture="leave"
  >
    <template #item-icon="{ item }">
      <span
        :data-nav-id="item.id"
        class="inline-flex items-center justify-center shrink-0"
        :class="byId.get(item.id)?.detail ? ['size-7 rounded-lg', byId.get(item.id)?.iconWrapClass] : ''"
      >
        <component :is="byId.get(item.id)?.icon" class="size-4" :class="byId.get(item.id)?.iconClass" />
      </span>
    </template>
    <template #item-extra="{ item }">
      <span v-if="byId.get(item.id)?.detail" class="nav-preview truncate text-[11px] font-normal text-zinc-400">
        {{ byId.get(item.id)?.subtitle }}
      </span>
      <span v-if="byId.get(item.id)?.time" class="nav-time text-[10px] text-zinc-500">{{ byId.get(item.id)?.time }}</span>
      <span v-if="item.badge !== undefined" class="nav-count rounded-full px-1.5 text-[11px] tabular-nums" :class="byId.get(item.id)?.badgeClass">
        {{ item.badge }}
      </span>
    </template>
  </MyNavList>
</template>

<script setup lang="ts" generic="T extends SidebarEntry">
import { computed } from 'vue'
import { MyNavList } from '@mingyue-ui/vue'
import type { SidebarEntry } from '@/composables/useCollapsibleSidebar'

const props = defineProps<{
  label: string
  items: T[]
  selected: string
  compact: boolean
  horizontalOnMobile?: boolean
}>()
const emit = defineEmits<{
  select: [item: T]
  hover: [event: Event, item: T, anchor?: HTMLElement]
  leave: []
}>()

const classes = computed(() => ({ compact: props.compact, responsive: props.horizontalOnMobile }))
const byId = computed(() => new Map(props.items.map(item => [item.id, item])))

function select(id: string) {
  emit('leave')
  const item = byId.value.get(id)
  if (item) emit('select', item)
}

// MyNavList 在按钮内部提供图标插槽，悬浮提示以整个按钮为锚点。
function hover(event: Event) {
  if (!props.compact || !(event.target instanceof HTMLButtonElement)) return
  const id = event.target.querySelector<HTMLElement>('[data-nav-id]')?.dataset.navId
  const entry = id && byId.value.get(id)
  if (entry) emit('hover', event, entry, event.target)
}

function leave(event: Event) {
  if (event.target instanceof HTMLButtonElement) emit('leave')
}
</script>

<style scoped>
.app-sidebar-nav {
  flex: none;
  container: sidebar-nav / inline-size;
}
.app-sidebar-nav :deep(.my-nav-item) {
  position: relative;
  padding: 0.5rem 0.625rem;
}
.nav-actions {
  opacity: 0;
  width: 0;
  overflow: hidden;
}
.group:is(:hover, :focus-within) .nav-actions {
  width: auto;
  opacity: 1;
}
@media (hover: none) {
  .nav-actions { width: auto; opacity: 1; }
}
.app-sidebar-nav:not(.compact) :deep(.my-nav-item:has(.nav-preview)) {
  padding-bottom: 1.375rem;
}
.app-sidebar-nav:not(.compact) :deep(.my-nav-item:has(.nav-preview) [data-nav-id]) {
  transform: translateY(0.4375rem);
}
.nav-preview {
  position: absolute;
  left: 2.875rem;
  right: 0.625rem;
  bottom: 0.375rem;
}
.nav-time { flex-shrink: 0; }

@media (width < 64rem) {
  .responsive { overflow-x: auto; scrollbar-width: none; }
  .responsive :deep(.my-nav-list-group) { flex-direction: row; }
  .responsive :deep(.my-nav-item), .responsive .group { width: auto; flex-shrink: 0; }
  .responsive .nav-actions { width: auto; opacity: 1; }
}
/* 只在实际收成图标栏时压缩，文件页切到横向导航后自然恢复文字。 */
@container sidebar-nav (width <= 60px) {
  .app-sidebar-nav :deep(.my-nav-item) {
    width: 2.5rem;
    height: 2.5rem;
    margin-inline: auto;
    padding: 0;
    justify-content: center;
  }
  .app-sidebar-nav :deep(.my-nav-item > span:first-child) { justify-content: center; }
  .nav-actions, .nav-text, .nav-preview, .nav-time { display: none; }
  .nav-count { width: 0.5rem; height: 0.5rem; padding: 0; overflow: hidden; background: var(--my-accent-top); }
  .app-sidebar-nav :deep([data-nav-id] + span) {
    position: absolute;
    width: 1px;
    height: 1px;
    clip-path: inset(50%);
  }
  .nav-count, .my-nav-item > [title] {
    position: absolute;
    right: 0;
    top: 0;
  }
}
</style>
