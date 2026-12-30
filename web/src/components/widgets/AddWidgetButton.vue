<template>
  <MyButton type="button" size="icon-sm" :variant="active ? 'soft' : 'ghost'"
    :disabled="disabled" :title="hint" :aria-label="hint" @click="activate">
    <PictureInPicture2 class="size-4" />
  </MyButton>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { PictureInPicture2 } from 'lucide-vue-next'
import { MyButton } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'
import { useWidgetStore, widgetNames, type WidgetKind } from '@/stores/widgets'

const props = defineProps<{
  kind: WidgetKind
  target?: string
  label?: string
  disabled?: boolean
  onActivate?: () => void
}>()
const { t } = useI18n()
const widgets = useWidgetStore()
const active = computed(() => widgets.get(props.kind)?.target === (props.target ?? ''))
const hint = computed(() => props.label ||
  t(active.value ? 'widget.show' : 'widget.add') + ' · ' + t(widgetNames[props.kind]))
function activate() {
  if (props.onActivate) props.onActivate()
  else widgets.add(props.kind, props.target)
}
</script>
