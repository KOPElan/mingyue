<template>
  <div class="lp-root @container/toolbar flex flex-col min-h-[420px] select-none" :class="{ 'is-editing': editMode }">
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderSearch
      v-model="searchQuery"
      :placeholder="t('allApps.searchPlaceholder')"
    >
      <template #suffix>
        <MyButton
          variant="ghost" size="xs" class="shrink-0"
          :title="sortTitle"
          @click="cycleSort"
        >
          {{ sortShortLabel }}
        </MyButton>
      </template>
    </AppHeaderSearch>

    <section class="pt-1 pb-4" :class="portal.isMobile ? 'flex items-center gap-2' : 'app-toolbar'">
      <AppCategoryFilter
        v-if="allCategories.length"
        v-model="activeCategory" :categories="allCategories"
        :all-label="t('allApps.allCat', { count: portal.apps.length })"
        :mobile="portal.isMobile" class="app-toolbar-center gap-1.5"
      />
      <MyCapsule class="app-toolbar-end max-md:ml-auto h-9 shrink-0 px-1 gap-0.5">
        <MyButton
          :variant="editMode ? 'primary' : 'ghost'"
          size="sm" class="max-[360px]:!px-2"
          :aria-pressed="editMode"
          @click="toggleEditMode"
        >
          <Check v-if="editMode" class="w-3.5 h-3.5" />
          <Pencil v-else class="w-3.5 h-3.5" />
          <span>{{ editMode ? t('allApps.doneEdit') : t('allApps.editMode') }}</span>
        </MyButton>

        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />

        <MyButton
          variant="ghost" size="sm" class="max-[360px]:!px-2"
          @click="openCreateModal"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('allApps.newApp') }}</span>
        </MyButton>
      </MyCapsule>
    </section>

    <!-- 手机单列列表，桌面图标网格 -->
    <section v-if="filteredApps.length === 0" class="flex-1 flex items-center justify-center py-16 text-sm text-zinc-400">
      {{ t('allApps.empty') }}
    </section>

    <section
      v-else
      class="flex-1 pb-6 md:px-6 md:pt-3"
    >
      <div class="grid grid-cols-1 md:grid-cols-5 lg:grid-cols-6 md:gap-3">
        <div
          v-for="app in filteredApps"
          :key="app.id"
          class="lp-tile group relative rounded-xl md:rounded-2xl border px-2 py-2.5 md:px-2.5 md:pt-4 md:pb-3 flex md:flex-col items-center gap-3 md:gap-2.5 cursor-pointer transition-colors duration-150"
          :role="editMode ? undefined : 'button'"
          :tabindex="editMode ? undefined : 0"
          @keydown.enter.self.prevent="handleTileClick(app)"
          @keydown.space.self.prevent="handleTileClick(app)"
          :class="
            editMode && selectedIds.has(app.id)
              ? 'bg-sky-500/14 border-sky-400/40 shadow-[inset_0_1px_0_rgba(255,255,255,0.12)]'
              : 'bg-transparent border-transparent hover:bg-[var(--my-canvas-row-hover)] hover:border-[var(--my-canvas-border)]'
          "
          @click="handleTileClick(app)"
        >
          <!-- 仅自定义应用可多选 -->
          <input
            v-if="editMode && !app.is_system"
            type="checkbox"
            :checked="selectedIds.has(app.id)"
            :aria-label="localizeAppTitle(app)"
            class="my-checkbox shrink-0 md:absolute md:top-2 md:left-2 z-20"
            @click.stop="toggleSelect(app.id)"
          />

          <!-- 编辑操作放在行尾，桌面网格内固定在右上角 -->
          <MyCapsule
            v-if="editMode"
            class="order-last shrink-0 md:absolute md:top-1.5 md:right-1.5 z-20 h-7 px-0.5 gap-0.5"
            @click.stop
          >
            <MyButton
              :title="t('common.edit')"
              :aria-label="t('common.edit')"
              variant="ghost" size="icon-xs"
              @click.stop="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </MyButton>
            <MyButton
              :disabled="app.is_system"
              :title="app.is_system ? t('allApps.coreProtectedHint') : t('common.delete')"
              :aria-label="app.is_system ? t('allApps.coreProtectedHint') : t('common.delete')"
              variant="ghost" size="icon-xs"
              :class="app.is_system ? 'opacity-35 cursor-not-allowed' : 'hover:!bg-rose-500/18 hover:!text-rose-400'"
              @click.stop="!app.is_system && deleteSingleApp(app)"
            >
              <Trash2 class="w-3 h-3" />
            </MyButton>
          </MyCapsule>

          <div class="lp-squircle-wrap relative shrink-0">
            <AppIcon
              :icon="app.icon"
              :accent="app.accent"
              :size="portal.isMobile ? 'dock' : 'xl'"
              class="lp-squircle"
            />
            <span
              v-if="!editMode && app.url === '/apps/anydrop' && telemetry.anydropUnread > 0"
              class="keep-light-text absolute -top-1.5 -right-1.5 z-20 min-w-[20px] h-5 px-1.5 rounded-full bg-rose-500 text-white text-[11px] font-semibold flex items-center justify-center shadow-md ring-2 ring-(--my-canvas-bg)/70"
            >
              {{ telemetry.anydropUnread > 99 ? '99+' : telemetry.anydropUnread }}
            </span>
            <span
              v-else-if="!editMode && portal.getAppStackState(app)"
              :title="
                portal.getAppStackState(app) === 'running'
                  ? '运行中'
                  : portal.getAppStackState(app) === 'stopped'
                    ? '未启动'
                    : '容器不存在'
              "
              class="absolute -bottom-0.5 -right-0.5 z-20 w-3 h-3 rounded-full ring-2 ring-(--my-canvas-bg)/80"
              :class="
                portal.getAppStackState(app) === 'running'
                  ? 'bg-emerald-400'
                  : portal.getAppStackState(app) === 'stopped'
                    ? 'bg-amber-400'
                    : 'bg-rose-400'
              "
            />
          </div>

          <span class="min-w-0 max-md:flex-1 text-sm md:text-[13px] font-medium text-zinc-100 leading-tight max-md:truncate md:text-center md:line-clamp-2 md:max-w-[96px]">
            {{ localizeAppTitle(app) }}
          </span>
        </div>
      </div>
    </section>

    <!-- 底部悬浮批量删除胶囊 -->
    <div v-if="editMode && selectedDeletableCount > 0" class="pb-3 flex justify-center">
      <MyCapsule class="h-[38px] px-1.5 gap-1 text-xs">
        <span class="px-2.5 font-medium text-zinc-200">
          {{ t('allApps.selectedCount', { count: selectedDeletableCount }) }}
        </span>
        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
        <MyButton
          :disabled="batchBusy"
          variant="ghost" size="sm" class="hover:!bg-rose-500/18 hover:!text-rose-400"
          @click="runBatchDelete"
        >
          <Trash2 class="w-3.5 h-3.5 text-rose-400" />
          <span>{{ t('allApps.batchDelete') }}</span>
        </MyButton>
        <div class="h-4 w-px bg-[var(--my-canvas-border)] shrink-0" />
        <MyButton
          variant="ghost" size="sm"
          @click="clearSelection"
        >
          {{ t('common.cancel') }}
        </MyButton>
      </MyCapsule>
    </div>

    <AppFormModal
      :open="modalOpen"
      :editing-app="editingApp"
      @close="modalOpen = false"
      @save="saveApp"
    />
  </div>
</template>

<script setup lang="ts">
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyCapsule } from '@mingyue-ui/vue'
import { computed, ref, watch } from 'vue'
import { Check, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput } from '@/api/client'
import AppCategoryFilter from '@/components/AppCategoryFilter.vue'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
import AppHeaderSearch from '@/components/AppHeaderSearch.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const searchQuery = ref('')
const activeCategory = ref('')
const sortBy = ref<'created_desc' | 'created_asc' | 'name_asc' | 'name_desc'>('created_desc')
const editMode = ref(false)
const selectedIds = ref<Set<number>>(new Set())
const batchBusy = ref(false)

const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)

const allCategories = computed(() => {
  const seen = new Set<string>()
  const list: string[] = []
  for (const a of portal.apps) {
    const c = (a.category || '').trim()
    if (c && !seen.has(c)) {
      seen.add(c)
      list.push(c)
    }
  }
  return list
})

watch(allCategories, categories => {
  if (!categories.includes(activeCategory.value)) activeCategory.value = ''
})

const sortShortLabel = computed(() => {
  switch (sortBy.value) {
    case 'created_asc':
      return t('allApps.sortShortAsc')
    case 'name_asc':
      return t('allApps.sortShortNameAsc')
    case 'name_desc':
      return t('allApps.sortShortNameDesc')
    default:
      return t('allApps.sortShortDesc')
  }
})

const sortTitle = computed(() => {
  switch (sortBy.value) {
    case 'created_asc':
      return t('allApps.sortCreatedAsc')
    case 'name_asc':
      return t('allApps.sortNameAsc')
    case 'name_desc':
      return t('allApps.sortNameDesc')
    default:
      return t('allApps.sortCreatedDesc')
  }
})

function cycleSort() {
  const order: Array<'created_desc' | 'created_asc' | 'name_asc' | 'name_desc'> = [
    'created_desc',
    'created_asc',
    'name_asc',
    'name_desc',
  ]
  const idx = order.indexOf(sortBy.value)
  sortBy.value = order[(idx + 1) % order.length] ?? 'created_desc'
}

const filteredApps = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  const base = portal.apps.filter((a) => {
    if (activeCategory.value && a.category?.trim() !== activeCategory.value) return false
    if (!q) return true
    const title = localizeAppTitle(a).toLowerCase()
    const sub = localizeAppSubtitle(a).toLowerCase()
    const cat = localizeCategory(a.category).toLowerCase()
    return (
      title.includes(q) ||
      sub.includes(q) ||
      a.url.toLowerCase().includes(q) ||
      cat.includes(q)
    )
  })

  base.sort((a, b) => {
    if (sortBy.value === 'name_asc') {
      return localizeAppTitle(a).localeCompare(localizeAppTitle(b))
    }
    if (sortBy.value === 'name_desc') {
      return localizeAppTitle(b).localeCompare(localizeAppTitle(a))
    }
    const ta = new Date(a.created_at).getTime() || a.id
    const tb = new Date(b.created_at).getTime() || b.id
    if (sortBy.value === 'created_asc') {
      return ta - tb || a.id - b.id
    }
    return tb - ta || b.id - a.id
  })
  return base
})

const selectedDeletableCount = computed(() => {
  let count = 0
  for (const a of portal.apps) {
    if (selectedIds.value.has(a.id) && !a.is_system) count++
  }
  return count
})

function toggleEditMode() {
  editMode.value = !editMode.value
  if (!editMode.value) {
    clearSelection()
  }
}

function toggleSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedIds.value = next
}

function clearSelection() {
  selectedIds.value = new Set()
}

function handleTileClick(app: PortalApp) {
  if (editMode.value) {
    if (!app.is_system) {
      toggleSelect(app.id)
    } else {
      openEditModal(app)
    }
    return
  }
  portal.launchApp(app, router)
}

function openCreateModal() {
  editingApp.value = null
  modalOpen.value = true
}

function openEditModal(app: PortalApp) {
  editingApp.value = app
  modalOpen.value = true
}

async function saveApp(payload: PortalAppInput) {
  try {
    if (editingApp.value) {
      await portal.updateApp(editingApp.value.id, payload)
      toast.success(t('home.shortcutUpdated'))
    } else {
      await portal.createApp(payload)
      toast.success(t('home.shortcutAdded'))
    }
    modalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function deleteSingleApp(app: PortalApp) {
  if (app.is_system) {
    toast.info(t('allApps.coreProtectedHint'))
    return
  }
  if (!(await confirmAction(t('home.confirmRemove', { title: localizeAppTitle(app) })))) return
  try {
    await portal.deleteApp(app.id)
    const next = new Set(selectedIds.value)
    next.delete(app.id)
    selectedIds.value = next
    toast.success(t('home.shortcutRemoved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

async function runBatchDelete() {
  const ids = Array.from(selectedIds.value)
  if (ids.length === 0 || selectedDeletableCount.value === 0) return
  if (!(await confirmAction(t('allApps.confirmBatchDelete', { count: selectedDeletableCount.value })))) {
    return
  }
  batchBusy.value = true
  try {
    const affected = await portal.batchAppsAction('delete', ids)
    toast.success(t('allApps.batchDone', { count: affected }))
    clearSelection()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  } finally {
    batchBusy.value = false
  }
}
</script>

<style scoped>
@media (width < 48rem) {
  .lp-tile:not(:last-child)::after {
    content: '';
    position: absolute;
    inset: auto 0 -1px 3.75rem;
    height: 1px;
    background: var(--my-canvas-border);
  }
}

.lp-squircle-wrap {
  transition: transform 0.22s cubic-bezier(0.22, 1, 0.36, 1);
}

.lp-squircle {
  position: relative;
  overflow: hidden;
  transition: box-shadow 0.22s ease;
}

.lp-squircle::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.26) 0%,
    rgba(255, 255, 255, 0.03) 45%,
    rgba(0, 0, 0, 0.12) 100%
  );
  pointer-events: none;
}

@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .lp-root:not(.is-editing) .lp-tile:hover .lp-squircle-wrap {
    transform: translateY(-4px) scale(1.06);
  }
}

@media (prefers-reduced-motion: no-preference) {
  .lp-root:not(.is-editing) .lp-tile:active .lp-squircle-wrap {
    transform: translateY(-1px) scale(0.98);
  }
}

@keyframes lp-jiggle {
  0%,
  100% {
    transform: rotate(-1.4deg);
  }
  50% {
    transform: rotate(1.4deg);
  }
}

.is-editing .lp-tile:nth-child(odd) .lp-squircle-wrap {
  animation: lp-jiggle 0.28s ease-in-out infinite;
}

.is-editing .lp-tile:nth-child(even) .lp-squircle-wrap {
  animation: lp-jiggle 0.31s ease-in-out infinite reverse;
}
</style>
