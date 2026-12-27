<template>
  <div class="flex items-center gap-1.5 min-w-0">
    <!-- 应用自定义快捷菜单 / 搜索框挂载点 -->
    <div
      :id="targetId"
      class="flex items-center gap-1.5 min-w-0"
    />

    <!-- 公共刷新按钮（默认仅显示图标；仅在自定义了非默认图标且提供文字时附带文字） -->
    <MyButton
      v-if="slot.active.value"
      class="shrink-0"
      variant="ghost"
      :size="showText ? 'sm' : 'icon-sm'"
      :disabled="slot.disabled.value"
      :title="slot.title.value || slot.label.value || t('common.refresh')"
      :aria-label="slot.title.value || slot.label.value || t('common.refresh')"
      @click="slot.triggerRefresh"
    >
      <component
        :is="slot.icon.value || RefreshCw"
        class="w-3.5 h-3.5 shrink-0"
        :class="slot.loading.value ? 'animate-spin' : ''"
      />
      <span v-if="showText" class="hidden sm:inline">{{ slot.label.value }}</span>
    </MyButton>
  </div>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
import { computed } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import {
  getAppHeaderTargetId,
  registerAppHeaderTarget,
  useAppHeaderSlot,
  type AppHeaderTarget,
} from '@/composables/useAppHeader'
import { useI18n } from '@/i18n'

const props = defineProps<{
  target: AppHeaderTarget
}>()

const { t } = useI18n()
registerAppHeaderTarget(props.target)

const targetId = computed(() => getAppHeaderTargetId(props.target))
const slot = useAppHeaderSlot(props.target)
const showText = computed(() => Boolean(slot.icon.value && slot.label.value))
</script>
