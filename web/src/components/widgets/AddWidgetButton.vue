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
import type { WidgetKind } from '@/widgets/registry'
import { useWidget } from '@/widgets/useWidget'

const props = defineProps<{
  kind: WidgetKind
  target?: string
  label?: string
  disabled?: boolean
  onActivate?: () => void
}>()
const { t } = useI18n()
const { definition, instance, show } = useWidget(() => props.kind)
const active = computed(() => instance.value?.target === (props.target ?? ''))
const hint = computed(() => props.label ||
  t(active.value ? 'widget.show' : 'widget.add') + ' · ' + t(definition.value.title))
function activate() {
  if (props.onActivate) props.onActivate()
  else show(props.target)
}
</script>
