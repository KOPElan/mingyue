<template>
  <MyNavList
    class="app-sidebar-nav"
    :items="entries"
    :aria-label="label"
    :model-value="selected"
    :compact="compact && !horizontal"
    :horizontal="horizontal"
    :accent="false"
    @update:model-value="select"
    @item-enter="hover"
    @item-leave="emit('leave')"
  >
    <template #item-icon="{ item }">
      <span
        class="inline-flex items-center justify-center shrink-0"
        :class="entry(item).detail ? ['size-7 rounded-lg', entry(item).iconWrapClass] : ''"
      >
        <component :is="entry(item).icon" class="size-4" :class="entry(item).iconClass" />
      </span>
    </template>
    <template #item-extra="{ item }">
      <span v-if="entry(item).running" class="size-2 shrink-0 rounded-full bg-violet-400 animate-pulse" :class="{ 'absolute right-1 top-1': compact }" :title="entry(item).running" />
      <span v-if="item.meta" class="my-nav-meta">{{ item.meta }}</span>
      <span v-if="item.badge !== undefined && (!compact || entry(item).badgeClass)" class="my-nav-badge rounded-full tabular-nums" :class="entry(item).badgeClass">
        {{ item.badge }}
      </span>
    </template>
    <template v-if="$slots.actions" #item-action="{ item }">
      <slot name="actions" :item="entry(item)" />
    </template>
  </MyNavList>
</template>

<script setup lang="ts" generic="T extends SidebarEntry">
import { computed, onUnmounted, ref } from 'vue'
import { MyNavList, type MyNavListItem } from '@mingyue-ui/vue'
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

const media = props.horizontalOnMobile && typeof window !== 'undefined'
  ? window.matchMedia?.('(width < 64rem)') : undefined
const horizontal = ref(media?.matches ?? false)
function onResize(event: MediaQueryListEvent) {
  horizontal.value = event.matches
  emit('leave')
}
media?.addEventListener('change', onResize)
onUnmounted(() => media?.removeEventListener('change', onResize))

const entries = computed(() => props.items.map(item => ({
  id: item.id, label: item.label, badge: item.badge,
  subtitle: item.detail ? item.subtitle : undefined, meta: item.time,
})))
const byId = computed(() => new Map(props.items.map(item => [item.id, item])))
function entry(item: MyNavListItem) {
  return byId.value.get(item.id)!
}

function select(id: string) {
  emit('leave')
  const item = byId.value.get(id)
  if (item) emit('select', item)
}

function hover(event: MouseEvent | FocusEvent, item: MyNavListItem) {
  if (props.compact && !horizontal.value && event.currentTarget instanceof HTMLElement) {
    emit('hover', event, entry(item), event.currentTarget)
  }
}
</script>

<style scoped>
.app-sidebar-nav {
  flex: none;
}
@media (hover: hover) and (width >= 64rem) {
  .app-sidebar-nav :deep(.my-nav-row:not(:hover, :focus-within) .my-nav-actions) {
    width: 0;
    overflow: hidden;
  }
}
</style>
