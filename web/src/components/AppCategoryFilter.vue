<template>
  <div v-if="mobile" class="@container flex min-w-0 flex-1">
    <MyMenu
      :label="t('allApps.categories')"
      panel-class="min-w-40 max-w-[min(18rem,calc(100vw-2rem))] max-h-[min(22rem,60dvh)]"
    >
      <template #trigger="{ open }">
        <MyCapsule
          as="button" type="button" :glass="glass"
          class="h-9 max-w-[100cqi] cursor-pointer gap-2 px-3 text-xs font-medium"
          aria-haspopup="menu" :aria-expanded="open"
          :aria-label="t('allApps.categories') + ' · ' + currentLabel"
        >
          <span class="truncate">{{ currentLabel }}</span>
          <ChevronDown class="size-3.5 shrink-0 my-accent-text" />
        </MyCapsule>
      </template>
      <button
        v-for="option in options" :key="option.id" type="button" role="menuitem"
        class="my-menu-item min-h-10"
        :class="{ 'my-accent-active font-medium': model === option.id }"
        :aria-current="model === option.id"
        @click="model = option.id"
      >
        <span class="min-w-0 wrap-anywhere">{{ option.label }}</span>
        <Check v-if="model === option.id" class="size-4 shrink-0" />
      </button>
    </MyMenu>
  </div>
  <MyChipGroup v-else :label="t('allApps.categories')">
    <MyChip
      v-for="option in options" :key="option.id"
      :class="glass ? 'h-8' : '!py-1 !px-3 !text-xs whitespace-nowrap'"
      :active="model === option.id" @click="model = option.id"
    >
      {{ option.label }}
    </MyChip>
  </MyChipGroup>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Check, ChevronDown } from 'lucide-vue-next'
import { MyCapsule, MyChip, MyChipGroup, MyMenu } from '@mingyue-ui/vue'
import { localizeCategory, useI18n } from '@/i18n'

const props = defineProps<{ categories: string[]; allLabel: string; mobile: boolean; glass?: boolean }>()
const model = defineModel<string>({ required: true })
const { t } = useI18n()
const options = computed(() => [
  { id: '', label: props.allLabel },
  ...props.categories.map(id => ({ id, label: localizeCategory(id) })),
])
const currentLabel = computed(() => model.value ? localizeCategory(model.value) : props.allLabel)
</script>
