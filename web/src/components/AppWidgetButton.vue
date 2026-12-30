<template>
  <AddWidgetButton :kind="kind" :target="target" :label="label || t('widget.moveToWindow')"
    :size="kind === 'terminal' ? 'icon-xs' : 'icon-sm'"
    :disabled="disabled || moving || !active" @activate="move" />
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import AddWidgetButton from './widgets/AddWidgetButton.vue'

const props = defineProps<{
  kind: 'files' | 'terminal'
  target: string
  label?: string
  disabled?: boolean
  handoff?: (target: string) => boolean
}>()
const { t } = useI18n()
const portal = usePortalStore()
const session = useSessionStore()
const widgets = useWidgetStore()
const owner = widgets.account
const modal = inject('inAppModal', false)
const router = useRouter()
const route = useRoute()
const moving = ref(false)
let disposed = false
onBeforeUnmount(() => { disposed = true })

// A button may still exist while its route or window is being replaced.
const active = computed(() => {
  if (!session.authenticated || !owner || owner !== widgets.account) return false
  const path = '/apps/' + props.kind
  return modal ? !portal.isMobile && portal.activeModalAppPath === path
    : !portal.activeModalAppPath && route.path === path
})

async function move() {
  const { target } = props
  if (disposed || moving.value || props.disabled || !active.value || !target) return
  if (props.kind === 'terminal') {
    if (!props.handoff?.(target) || !widgets.get('terminal', target)) return
  } else {
    widgets.add('files', target)
    if (widgets.get('files')?.target !== target) return
  }
  if (!active.value) return
  if (modal) return portal.closeModalApp()
  moving.value = true
  try {
    await router.push('/')
  } finally {
    moving.value = false
  }
}
</script>
