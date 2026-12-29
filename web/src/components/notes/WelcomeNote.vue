<template>
  <div class="flex flex-col text-center items-center max-w-xs">
    <Archive v-if="archived" class="size-12 mb-5 text-muted" :stroke-width="1.25" />
    <div v-else class="illustration" aria-hidden="true">
      <div class="page">
        <span />
        <div v-for="n in 3" :key="n" class="flex items-center gap-1.5">
          <CircleCheck v-if="n === 1" class="size-3.5" />
          <Circle v-else class="size-3.5" />
          <span :style="{ width: n === 3 ? '45%' : '64%' }" />
        </div>
      </div>
      <Pencil class="pencil size-8" :stroke-width="1.6" />
    </div>
    <h2 class="text-xl font-semibold mb-2">{{ t(archived ? 'notes.noArchived' : 'notes.start') }}</h2>
    <p class="text-sm text-muted leading-relaxed">{{ t(archived ? 'notes.archivedHint' : 'notes.startHint') }}</p>
    <MyButton v-if="!archived" variant="primary" class="mt-6" @click="$emit('new')">
      <SquarePen class="size-4" />{{ t('notes.new') }}
    </MyButton>
  </div>
</template>

<script setup lang="ts">
import { Archive, Circle, CircleCheck, Pencil, SquarePen } from 'lucide-vue-next'
import { MyButton } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

defineProps<{ archived: boolean }>()
defineEmits<{ new: [] }>()
const { t } = useI18n()
</script>

<style scoped>
.illustration {
  position: relative;
  width: 5.5rem;
  height: 6rem;
  transform: rotate(-6deg);
  margin-bottom: 2rem;
}
.illustration::before, .page {
  position: absolute;
  inset: 0;
  border-radius: .875rem;
  border: 1px solid var(--my-canvas-border);
}
.illustration::before {
  content: '';
  background: linear-gradient(145deg, #ffda76, #ed971e);
  transform: translate(.375rem, -.25rem) rotate(16deg);
}
.page {
  display: grid;
  gap: .375rem;
  padding: .875rem;
  background: linear-gradient(145deg, #fffdf4, #fdf1d3);
  color: #c88718;
  box-shadow: var(--my-shadow-sm);
}
.page span { display: block; height: .2rem; background: #d9c9a7; border-radius: 1rem; }
.page > span { width: 75%; height: .35rem; background: #c28a28; }
.pencil { position: absolute; right: -.65rem; bottom: -.45rem; color: #97500a; fill: #ffcb54; transform: rotate(-5deg); }
</style>
